import type { FinanceRequestDetails } from '../api/client'
import { REQUEST_STATUS_LABELS, type RequestKind, type RequestStatus } from './requests'

export type TrackerStep = {
  status: RequestStatus
  label: string
  progress: 'completed' | 'current' | 'stopped' | 'next' | 'upcoming'
  reachedAt?: string
}

const STATUSES_IN_ORDER: Record<RequestKind, RequestStatus[]> = {
  order: ['pending_review', 'approved', 'ordered', 'arrived'],
  reimbursement: ['missing_receipt', 'in_review', 'approved', 'paid'],
}

export function requestTrackerSteps(request: FinanceRequestDetails): TrackerStep[] {
  const statusesInOrder = STATUSES_IN_ORDER[request.kind]
  const reachedAt = new Map<RequestStatus, string>()
  let latestStepIndex = 0
  let previousStatus: RequestStatus | undefined

  for (const event of request.events) {
    if (event.action !== 'status' || event.status === previousStatus) continue
    previousStatus = event.status
    reachedAt.set(event.status, event.occurredAt)
    const stepIndex = statusesInOrder.indexOf(event.status)
    if (stepIndex === -1) continue
    latestStepIndex = stepIndex
    for (const laterStatus of statusesInOrder.slice(stepIndex + 1)) reachedAt.delete(laterStatus)
  }

  const isStopped = request.status === 'rejected' || request.status === 'cancelled'
  const isLastStep = latestStepIndex === statusesInOrder.length - 1

  const steps = statusesInOrder.map((status, index): TrackerStep => {
    if (index === latestStepIndex + 1) return { status, label: REQUEST_STATUS_LABELS[status], progress: 'next' }
    if (index > latestStepIndex) return { status, label: REQUEST_STATUS_LABELS[status], progress: 'upcoming' }
    if (index === latestStepIndex && !isStopped && !isLastStep) {
      return { status, label: REQUEST_STATUS_LABELS[status], progress: 'current', reachedAt: reachedAt.get(status) }
    }
    if (index === 0) return { status, label: 'Submitted', progress: 'completed', reachedAt: request.createdAt }
    return { status, label: REQUEST_STATUS_LABELS[status], progress: 'completed', reachedAt: reachedAt.get(status) }
  })

  if (!isStopped) return steps
  return [
    ...steps.slice(0, latestStepIndex + 1),
    {
      status: request.status,
      label: REQUEST_STATUS_LABELS[request.status],
      progress: 'stopped',
      reachedAt: reachedAt.get(request.status),
    },
  ]
}

import type { FinanceRequest } from '../api/client'
import type { RequestStatus } from './requests'

export type ReviewAction = { label: string; newStatus: RequestStatus }

const APPROVE: ReviewAction = { label: 'Approve', newStatus: 'approved' }
const REJECT: ReviewAction = { label: 'Reject', newStatus: 'rejected' }

export function reviewActions(request: FinanceRequest): ReviewAction[] {
  switch (request.status) {
    case 'pending_review':
      return [APPROVE, REJECT]
    case 'missing_receipt':
      return [REJECT]
    case 'in_review':
      return [APPROVE, { label: 'Request another receipt', newStatus: 'missing_receipt' }, REJECT]
    case 'approved':
      return request.kind === 'order'
        ? [{ label: 'Mark as ordered', newStatus: 'ordered' }]
        : [{ label: 'Mark as paid', newStatus: 'paid' }]
    case 'ordered':
      return [{ label: 'Mark as ready for pickup', newStatus: 'arrived' }]
    default:
      return []
  }
}

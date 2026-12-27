import type { QueryClient } from '@tanstack/react-query'
import {
  getNewRequestFormQueryKey,
  getFinanceRequestQueryKey,
  listBudgetsQueryKey,
  listFinanceRequestsInfiniteQueryKey,
  type FinanceRequest,
  type FinanceRequestDetails,
} from '../api/client'

export type RequestKind = FinanceRequest['kind']
export type RequestStatus = FinanceRequest['status']

export const REQUEST_STATUS_LABELS: Record<RequestStatus, string> = {
  pending_review: 'Pending review',
  missing_receipt: 'Missing receipt',
  in_review: 'In review',
  approved: 'Approved',
  ordered: 'Ordered',
  arrived: 'Ready for pickup',
  paid: 'Paid',
  rejected: 'Rejected',
  cancelled: 'Cancelled',
}

export const REVIEW_STATUSES: Record<RequestKind, RequestStatus[]> = {
  order: ['pending_review', 'approved', 'ordered', 'arrived', 'rejected'],
  reimbursement: ['missing_receipt', 'in_review', 'approved', 'paid', 'rejected'],
}

const NEXT_REVIEW_STATUS: Partial<Record<RequestStatus, RequestStatus>> = {
  pending_review: 'approved',
  in_review: 'approved',
  ordered: 'arrived',
}

export function suggestedNextStatus(request: FinanceRequest): RequestStatus {
  if (request.status === 'approved') return request.kind === 'order' ? 'ordered' : 'paid'
  return NEXT_REVIEW_STATUS[request.status] ?? request.status
}

export function isAwaitingReview(status: RequestStatus) {
  return status === 'pending_review' || status === 'missing_receipt' || status === 'in_review'
}

export function isFinished(status: RequestStatus) {
  return status === 'arrived' || status === 'paid' || status === 'rejected' || status === 'cancelled'
}

const dollarFormat = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' })

export function formatCents(cents: number) {
  return dollarFormat.format(cents / 100)
}

export function centsFromDollars(dollars: string): number | null {
  const amount = Number(dollars)
  return dollars.trim() && Number.isFinite(amount) && amount >= 0 ? Math.round(amount * 100) : null
}

export function dollarsFromCents(cents: number | null | undefined) {
  return cents == null ? '' : (cents / 100).toFixed(2)
}

export function requestAmount(request: FinanceRequest) {
  return formatCents(request.finalCents ?? request.requestedCents)
}

export function formatDateOnly(date: string) {
  const [year, month, day] = date.split('-').map(Number)
  return new Date(year!, month! - 1, day).toLocaleDateString()
}

export function showUpdatedRequest(queryClient: QueryClient, request: FinanceRequestDetails) {
  queryClient.setQueryData(getFinanceRequestQueryKey({ path: { requestId: request.id } }), request)
  void queryClient.invalidateQueries({ queryKey: listFinanceRequestsInfiniteQueryKey() })
  void queryClient.invalidateQueries({ queryKey: listBudgetsQueryKey() })
  void queryClient.invalidateQueries({ queryKey: getNewRequestFormQueryKey() })
}

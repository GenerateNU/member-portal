import { useMutation, useQueryClient } from '@tanstack/react-query'
import { reviewFinanceRequestMutation, type FinanceRequestDetails } from '../api/client'
import { showUpdatedRequest, type RequestStatus } from './requests'

export function useSubmitReview(request: FinanceRequestDetails) {
  const queryClient = useQueryClient()
  const review = useMutation({
    ...reviewFinanceRequestMutation(),
    onSuccess: (updated) => showUpdatedRequest(queryClient, updated),
  })

  return {
    isPending: review.isPending,
    pendingStatus: review.isPending ? review.variables.body.status : undefined,
    error: review.error,
    submit: ({ status, finalCents, note }: { status: RequestStatus; finalCents: number | null; note: string }) =>
      review.mutate({
        path: { requestId: request.id },
        body: { status, finalCents, note: note.trim() || undefined, lastSeenEventId: request.events.at(-1)!.id },
      }),
  }
}

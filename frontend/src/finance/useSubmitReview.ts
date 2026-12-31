import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { getFinanceRequestQueryKey, reviewFinanceRequestMutation, type FinanceRequestDetails } from '../api/client'
import type { RequestStatus } from './requests'
import { useShowUpdatedRequest } from './useShowUpdatedRequest'

export type SubmitReview = ReturnType<typeof useSubmitReview>

const latestEventId = (request: FinanceRequestDetails) => request.events.at(-1)!.id

export function useSubmitReview(request: FinanceRequestDetails) {
  const queryClient = useQueryClient()
  const showUpdatedRequest = useShowUpdatedRequest()
  const [lastCheckedEventId, setLastCheckedEventId] = useState(() => latestEventId(request))
  const review = useMutation({
    ...reviewFinanceRequestMutation(),
    onSuccess: (updated) => {
      setLastCheckedEventId(latestEventId(updated))
      showUpdatedRequest(updated)
    },
    onError: async (error) => {
      if (error.status !== 409) return
      await queryClient.invalidateQueries({
        queryKey: getFinanceRequestQueryKey({ path: { requestId: request.id } }),
      })
    },
  })

  return {
    isPending: review.isPending,
    pendingStatus: review.isPending ? review.variables.body.status : undefined,
    error: review.error,
    clearError: review.reset,
    hasUncheckedChanges: !review.isPending && latestEventId(request) !== lastCheckedEventId,
    markChangesChecked: () => {
      setLastCheckedEventId(latestEventId(request))
      review.reset()
    },
    submit: (
      { status, finalCents, note }: { status: RequestStatus; finalCents: number | null; note: string },
      onReviewed: () => void,
    ) =>
      review.mutate(
        {
          path: { requestId: request.id },
          body: { status, finalCents, note: note.trim() || undefined, lastSeenEventId: lastCheckedEventId },
        },
        { onSuccess: onReviewed },
      ),
  }
}

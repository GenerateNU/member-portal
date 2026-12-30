import { useQueryClient } from '@tanstack/react-query'
import {
  countFinanceRequestsQueryKey,
  getFinanceRequestQueryKey,
  getNewRequestFormQueryKey,
  listBudgetsQueryKey,
  listFinanceRequestsInfiniteQueryKey,
  type FinanceRequestDetails,
} from '../api/client'

export function useShowUpdatedRequest() {
  const queryClient = useQueryClient()
  return (request: FinanceRequestDetails) => {
    queryClient.setQueryData(getFinanceRequestQueryKey({ path: { requestId: request.id } }), request)
    void queryClient.invalidateQueries({ queryKey: listFinanceRequestsInfiniteQueryKey() })
    void queryClient.invalidateQueries({ queryKey: countFinanceRequestsQueryKey() })
    void queryClient.invalidateQueries({ queryKey: listBudgetsQueryKey() })
    void queryClient.invalidateQueries({ queryKey: getNewRequestFormQueryKey() })
  }
}

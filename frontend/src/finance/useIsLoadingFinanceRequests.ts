import { useIsFetching } from '@tanstack/react-query'
import { listFinanceRequestsInfiniteQueryKey } from '../api/client'

export function useIsLoadingFinanceRequests(): boolean {
  const loadingCount = useIsFetching({
    queryKey: listFinanceRequestsInfiniteQueryKey(),
    predicate: (query) => query.state.data === undefined,
  })
  return loadingCount > 0
}

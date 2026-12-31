import { useIsFetching } from '@tanstack/react-query'
import { useState } from 'react'
import { listFinanceRequestsInfiniteQueryKey } from '../api/client'
import { useDebounced } from '../hooks/useDebounced'

const SEARCH_DELAY_MS = 250

export function useRequestSearch() {
  const [search, setSearch] = useState('')
  const debouncedSearch = useDebounced(search.trim(), SEARCH_DELAY_MS)
  const loadingListCount = useIsFetching({
    queryKey: listFinanceRequestsInfiniteQueryKey(),
    predicate: (query) => query.state.data === undefined,
  })
  const searching = search.trim() !== debouncedSearch || (search !== '' && loadingListCount > 0)
  return { search, setSearch, debouncedSearch, searching }
}

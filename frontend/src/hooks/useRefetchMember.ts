import { useQueryClient } from '@tanstack/react-query'
import { getOrgChartQueryKey, getUserQueryKey, listUsersQueryKey } from '../api/client'

/** Refreshes a member after a change to them. Resolves once their profile, but not the members list or org chart, has reloaded. */
export function useRefetchMember(userId: string) {
  const queryClient = useQueryClient()
  return async () => {
    void queryClient.invalidateQueries({ queryKey: listUsersQueryKey() })
    void queryClient.invalidateQueries({ queryKey: getOrgChartQueryKey() })
    await queryClient.invalidateQueries({ queryKey: getUserQueryKey({ path: { userId } }) })
  }
}

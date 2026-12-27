import { useQueryClient } from '@tanstack/react-query'
import { getUserQueryKey, listUsersQueryKey } from '../api/client'

/** Refreshes a member after a change to them. Resolves once their profile, but not the members list, has reloaded. */
export function useRefetchMember(userId: number) {
  const queryClient = useQueryClient()
  return async () => {
    void queryClient.invalidateQueries({ queryKey: listUsersQueryKey() })
    await queryClient.invalidateQueries({ queryKey: getUserQueryKey({ path: { userId } }) })
  }
}

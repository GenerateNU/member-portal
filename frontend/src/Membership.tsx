import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  errorMessage,
  getUserQueryKey,
  listUsersQueryKey,
  setRoleMutation,
  type User,
} from './api/client'
import { ROLE_LABELS, ROLES_IN_RANK_ORDER, type Role } from './roles'

function useRefetchMember(userId: number) {
  const queryClient = useQueryClient()
  return async () => {
    void queryClient.invalidateQueries({ queryKey: listUsersQueryKey() })
    await queryClient.invalidateQueries({ queryKey: getUserQueryKey({ path: { userId } }) })
  }
}

export function RoleSelect({ user }: { user: User }) {
  const refetchMember = useRefetchMember(user.id)
  const setRole = useMutation({ ...setRoleMutation(), onSuccess: refetchMember })
  const shownRole = setRole.isPending ? setRole.variables.body.role : user.role

  return (
    <div className="stack membership-field">
      <select
        aria-label="Role"
        value={shownRole}
        aria-busy={setRole.isPending || undefined}
        disabled={setRole.isPending}
        onChange={(e) => setRole.mutate({ path: { userId: user.id }, body: { role: e.target.value as Role } })}
      >
        {ROLES_IN_RANK_ORDER.map((r) => (
          <option key={r} value={r}>
            {ROLE_LABELS[r]}
          </option>
        ))}
      </select>
      {setRole.error && (
        <p className="error" role="alert">
          {errorMessage(setRole.error)}
        </p>
      )}
    </div>
  )
}

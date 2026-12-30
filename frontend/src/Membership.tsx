import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router'
import {
  getUserQueryKey,
  listCapabilityHistoryInfiniteQueryKey,
  listUsersQueryKey,
  setAccountExpiryMutation,
  setBranchMutation,
  setRoleMutation,
  type CurrentUser,
  type User,
} from './api/client'
import { BranchSquare } from './BranchLabel'
import { useBranches } from './branches'
import { canViewAllMembers } from './capabilities'
import { dateInputValue, startOfLocalDay } from './dates'
import { useRefetchMember } from './hooks/useRefetchMember'
import { memberDisplayName } from './names'
import { ROLE_LABELS, type Role } from './roles'
import { Select } from './Select'
import { Button } from './ui/Button'
import { ErrorMessage } from './ui/ErrorMessage'
import { Input } from './ui/FormControls'
import { useToast } from './useToast'

const membershipFieldClassName = 'flex max-w-md flex-col gap-2'

export function RoleSelect({ user, roles }: { user: User; roles: Role[] }) {
  const refetchMember = useRefetchMember(user.id)
  const queryClient = useQueryClient()
  const setRole = useMutation({
    ...setRoleMutation(),
    onSuccess: async () => {
      // A role can bring or remove capabilities.
      void queryClient.invalidateQueries({
        queryKey: listCapabilityHistoryInfiniteQueryKey({ path: { userId: user.id } }),
      })
      await refetchMember()
    },
  })
  const shownRole = setRole.isPending ? setRole.variables.body.role : user.role

  return (
    <div className={membershipFieldClassName}>
      <Select
        label="Role"
        value={shownRole}
        pending={setRole.isPending}
        options={roles.map((r) => ({ value: r, label: ROLE_LABELS[r] }))}
        onChange={(role) => setRole.mutate({ path: { userId: user.id }, body: { role } })}
      />
      <ErrorMessage role="alert" error={setRole.error} />
    </div>
  )
}

export function BranchSelect({
  user,
  onlyBranchId,
  onSaved,
}: {
  user: Pick<User, 'id' | 'branch'>
  onlyBranchId?: string
  onSaved?: (user: User) => void
}) {
  const refetchMember = useRefetchMember(user.id)
  const branches = useBranches()
  const setBranch = useMutation({
    ...setBranchMutation(),
    onSuccess: async (saved) => {
      onSaved?.(saved)
      await refetchMember()
    },
  })
  const shownBranch = setBranch.isPending ? setBranch.variables.body.branch : user.branch

  return (
    <div className={membershipFieldClassName}>
      <Select
        label="Branch"
        value={shownBranch ?? ''}
        pending={branches.isPending || setBranch.isPending}
        options={[
          { value: '', label: 'None' },
          ...(branches.data ?? [])
            .filter((b) => !onlyBranchId || b.id === onlyBranchId)
            .map((b) => ({ value: b.id, label: b.name, icon: <BranchSquare color={b.color} /> })),
        ]}
        onChange={(branch) => setBranch.mutate({ path: { userId: user.id }, body: { branch: branch || undefined } })}
      />
      <ErrorMessage role="alert" error={branches.error} fallback="Could not load the branches" />
      <ErrorMessage role="alert" error={setBranch.error} />
    </div>
  )
}

const EARLIEST_EXPIRY_DATE = '2000-01-01'
const LATEST_EXPIRY_DATE = '9999-12-31'

export function AccountExpiryEditor({ me, user }: { me: CurrentUser; user: User }) {
  const refetchMember = useRefetchMember(user.id)
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const showToast = useToast()
  const losesSightOfExpired = !canViewAllMembers(me)
  const [draft, setDraft] = useState<string | null>(null)
  const setExpiry = useMutation({
    ...setAccountExpiryMutation(),
    onSuccess: async (saved) => {
      if (saved.expired && losesSightOfExpired) {
        // Refetching their profile now would fail, so only mark it as out of date.
        void queryClient.invalidateQueries({
          queryKey: getUserQueryKey({ path: { userId: user.id } }),
          refetchType: 'none',
        })
        void queryClient.invalidateQueries({ queryKey: listUsersQueryKey() })
        await navigate('/members', { replace: true })
        showToast(`${memberDisplayName(user)}’s account has expired.`)
        return
      }
      await refetchMember()
      setDraft(null)
    },
  })
  const savedDate = user.expiresAt ? dateInputValue(user.expiresAt) : ''
  const date = draft ?? savedDate
  const save = (expiresAt: string | null) => setExpiry.mutate({ path: { userId: user.id }, body: { expiresAt } })

  function submit(e: FormEvent) {
    e.preventDefault()
    if (!date) return
    const expiresAt = startOfLocalDay(date)
    const expiresNow = new Date(expiresAt) <= new Date()
    if (
      expiresNow &&
      !window.confirm(
        losesSightOfExpired
          ? 'This date is not in the future, so the account will lose all its access now. You can’t see expired accounts, so you won’t be able to undo this. Expire it?'
          : 'This date is not in the future, so the account will lose all its access now. Expire it?',
      )
    )
      return
    save(expiresAt)
  }

  return (
    <div className={membershipFieldClassName}>
      <form className="flex gap-2" onSubmit={submit}>
        <Input
          className="flex-1"
          type="date"
          min={EARLIEST_EXPIRY_DATE}
          max={LATEST_EXPIRY_DATE}
          aria-label="Account expires on"
          value={date}
          disabled={setExpiry.isPending}
          onChange={(e) => setDraft(e.target.value)}
        />
        <Button
          type="submit"
          busy={setExpiry.isPending && setExpiry.variables.body.expiresAt !== null}
          disabled={setExpiry.isPending || !date || date === savedDate}
        >
          Save
        </Button>
        {user.expiresAt && (
          <Button
            variant="secondary"
            busy={setExpiry.isPending && setExpiry.variables.body.expiresAt === null}
            disabled={setExpiry.isPending}
            onClick={() => save(null)}
          >
            Never expire
          </Button>
        )}
      </form>
      <ErrorMessage role="alert" error={setExpiry.error} />
    </div>
  )
}

import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import {
  errorMessage,
  getUserQueryKey,
  listUsersQueryKey,
  setAccountExpiryMutation,
  setRoleMutation,
  type User,
} from './api/client'
import { ROLE_LABELS, ROLES_IN_RANK_ORDER, type Role } from './roles'
import { Button } from './ui/Button'
import { Input, Select } from './ui/FormControls'

const membershipFieldClassName = 'flex max-w-md flex-col gap-2'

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
    <div className={membershipFieldClassName}>
      <Select
        className="w-full"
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
      </Select>
      {setRole.error && (
        <p className="text-sm text-red-700" role="alert">
          {errorMessage(setRole.error)}
        </p>
      )}
    </div>
  )
}

const EARLIEST_EXPIRY_DATE = '2000-01-01'
const LATEST_EXPIRY_DATE = '9999-12-31'

export function AccountExpiryEditor({ user }: { user: User }) {
  const refetchMember = useRefetchMember(user.id)
  const [draft, setDraft] = useState<string | null>(null)
  const setExpiry = useMutation({
    ...setAccountExpiryMutation(),
    onSuccess: async () => {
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
      !window.confirm('This date is not in the future, so the account will lose all its access now. Expire it?')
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
      {setExpiry.error && (
        <p className="text-sm text-red-700" role="alert">
          {errorMessage(setExpiry.error)}
        </p>
      )}
    </div>
  )
}

function dateInputValue(iso: string) {
  const d = new Date(iso)
  const twoDigits = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${twoDigits(d.getMonth() + 1)}-${twoDigits(d.getDate())}`
}

function startOfLocalDay(dateInput: string) {
  const [year, month, day] = dateInput.split('-').map(Number)
  return new Date(year!, month! - 1, day).toISOString()
}

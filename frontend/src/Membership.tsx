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
  const save = (expiresAt: string | null) =>
    setExpiry.mutate({ path: { userId: user.id }, body: { expiresAt } })

  function submit(e: FormEvent) {
    e.preventDefault()
    if (!date) return
    const expiresAt = startOfLocalDay(date)
    const expiresNow = new Date(expiresAt) <= new Date()
    if (expiresNow && !window.confirm('This date is not in the future, so the account will lose all its access now. Expire it?')) return
    save(expiresAt)
  }

  return (
    <div className="stack membership-field">
      <form className="row" onSubmit={submit}>
        <input
          type="date"
          min={EARLIEST_EXPIRY_DATE}
          max={LATEST_EXPIRY_DATE}
          aria-label="Account expires on"
          value={date}
          disabled={setExpiry.isPending}
          onChange={(e) => setDraft(e.target.value)}
        />
        <button
          type="submit"
          aria-busy={(setExpiry.isPending && setExpiry.variables.body.expiresAt !== null) || undefined}
          disabled={setExpiry.isPending || !date || date === savedDate}
        >
          Save
        </button>
        {user.expiresAt && (
          <button
            type="button"
            className="secondary"
            aria-busy={(setExpiry.isPending && setExpiry.variables.body.expiresAt === null) || undefined}
            disabled={setExpiry.isPending}
            onClick={() => save(null)}
          >
            Never expire
          </button>
        )}
      </form>
      {setExpiry.error && (
        <p className="error" role="alert">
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

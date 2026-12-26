import { useMutation } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import {
  errorMessage,
  setAccountExpiryMutation,
  setBranchMutation,
  setRoleMutation,
  setTeamMutation,
  type User,
} from './api/client'
import { BRANCH_LABELS, BRANCHES, type Branch } from './branches'
import { dateInputValue, startOfLocalDay } from './dates'
import { useRefetchMember } from './hooks/useRefetchMember'
import { ROLE_LABELS, ROLES_IN_RANK_ORDER, type Role } from './roles'
import { Button } from './ui/Button'
import { ErrorText } from './ui/ErrorText'
import { Input, Select } from './ui/FormControls'

const membershipFieldClassName = 'flex max-w-md flex-col gap-2'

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
      {setRole.error && <ErrorText role="alert">{errorMessage(setRole.error)}</ErrorText>}
    </div>
  )
}

export function BranchSelect({ user }: { user: User }) {
  const refetchMember = useRefetchMember(user.id)
  const setBranch = useMutation({ ...setBranchMutation(), onSuccess: refetchMember })
  const shownBranch = setBranch.isPending ? setBranch.variables.body.branch : user.branch

  return (
    <div className={membershipFieldClassName}>
      <Select
        className="w-full"
        aria-label="Branch"
        value={shownBranch ?? ''}
        aria-busy={setBranch.isPending || undefined}
        disabled={setBranch.isPending}
        onChange={(e) =>
          setBranch.mutate({
            path: { userId: user.id },
            body: { branch: (e.target.value || undefined) as Branch | undefined },
          })
        }
      >
        <option value="">None</option>
        {BRANCHES.map((b) => (
          <option key={b} value={b}>
            {BRANCH_LABELS[b]}
          </option>
        ))}
      </Select>
      {setBranch.error && <ErrorText role="alert">{errorMessage(setBranch.error)}</ErrorText>}
    </div>
  )
}

export function TeamEditor({ user }: { user: User }) {
  const refetchMember = useRefetchMember(user.id)
  const [draft, setDraft] = useState<string | null>(null)
  const setTeam = useMutation({
    ...setTeamMutation(),
    onSuccess: async () => {
      await refetchMember()
      setDraft(null)
    },
  })
  const savedTeam = user.team ?? ''
  const team = draft ?? savedTeam

  function submit(e: FormEvent) {
    e.preventDefault()
    setTeam.mutate({ path: { userId: user.id }, body: { team: team.trim() } })
  }

  return (
    <div className={membershipFieldClassName}>
      <form className="flex gap-2" onSubmit={submit}>
        <Input
          className="min-w-0 flex-1"
          aria-label="Team"
          placeholder="No team"
          maxLength={100}
          value={team}
          disabled={setTeam.isPending}
          onChange={(e) => setDraft(e.target.value)}
        />
        <Button type="submit" busy={setTeam.isPending} disabled={setTeam.isPending || team.trim() === savedTeam}>
          Save
        </Button>
      </form>
      {setTeam.error && <ErrorText role="alert">{errorMessage(setTeam.error)}</ErrorText>}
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
      {setExpiry.error && <ErrorText role="alert">{errorMessage(setExpiry.error)}</ErrorText>}
    </div>
  )
}

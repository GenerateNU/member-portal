import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useRef, useState, type FormEvent } from 'react'
import {
  listCapabilityHistoryInfiniteQueryKey,
  setAccountExpiryMutation,
  setBranchMutation,
  setRoleMutation,
  type User,
} from './api/client'
import { BranchSquare } from './BranchLabel'
import { useBranches } from './branches'
import { dateInputValue, formatDate, startOfLocalDay } from './dates'
import { useRefetchMember } from './hooks/useRefetchMember'
import { memberDisplayName } from './names'
import { ROLE_LABELS, type Role } from './roles'
import { Select } from './Select'
import { Button } from './ui/Button'
import { ErrorMessage } from './ui/ErrorMessage'
import { Input } from './ui/FormControls'
import { closeModal } from './ui/closeModal'
import { Modal } from './ui/Modal'
import { useToast } from './useToast'

const membershipFieldClassName = 'flex max-w-md flex-col gap-2'

export function RoleSelect({ user, roles }: { user: User; roles: Role[] }) {
  const refetchMember = useRefetchMember(user.id)
  const queryClient = useQueryClient()
  const showToast = useToast()
  const setRole = useMutation({
    ...setRoleMutation(),
    onSuccess: async (saved) => {
      // A role can bring or remove capabilities.
      void queryClient.invalidateQueries({
        queryKey: listCapabilityHistoryInfiniteQueryKey({ path: { userId: user.id } }),
      })
      await refetchMember()
      showToast(`Role changed to ${ROLE_LABELS[saved.role]}.`)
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
  const showToast = useToast()
  const setBranch = useMutation({
    ...setBranchMutation(),
    onSuccess: async (saved) => {
      onSaved?.(saved)
      await refetchMember()
      const branchName = branches.data?.find((b) => b.id === saved.branch)?.name ?? saved.branch
      showToast(branchName ? `Branch changed to ${branchName}.` : 'Branch removed.')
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

const riskyButtonClassName = 'not-disabled:hover:border-error not-disabled:hover:bg-error'

const EARLIEST_EXPIRY_DATE = '2000-01-01'
const LATEST_EXPIRY_DATE = '9999-12-31'

function describeSavedExpiry(user: User) {
  const account = `${memberDisplayName(user)}’s account`
  if (user.expired) return `${account} has expired.`
  return user.expiresAt ? `${account} now expires on ${formatDate(user.expiresAt)}.` : `${account} no longer expires.`
}

export function AccountExpiryEditor({ user }: { user: User }) {
  const refetchMember = useRefetchMember(user.id)
  const showToast = useToast()
  const [draft, setDraft] = useState<string | null>(null)
  /** The change waiting to be confirmed: expiring the account now, or never (null). */
  const [confirming, setConfirming] = useState<{ expiresAt: string | null } | null>(null)
  const modal = useRef<HTMLDialogElement>(null)
  const setExpiry = useMutation({
    ...setAccountExpiryMutation(),
    onSuccess: async (saved) => {
      await refetchMember()
      setDraft(null)
      await closeModal(modal.current)
      showToast(describeSavedExpiry(saved))
    },
  })
  const savedDate = user.expiresAt ? dateInputValue(user.expiresAt) : ''
  const date = draft ?? savedDate
  const save = (expiresAt: string | null) => setExpiry.mutate({ path: { userId: user.id }, body: { expiresAt } })

  function confirm(expiresAt: string | null) {
    setExpiry.reset()
    setConfirming({ expiresAt })
  }

  function submit(e: FormEvent) {
    e.preventDefault()
    if (!date) return
    const expiresAt = startOfLocalDay(date)
    if (new Date(expiresAt) > new Date()) {
      save(expiresAt)
      return
    }
    confirm(expiresAt)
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
            className={riskyButtonClassName}
            aria-haspopup="dialog"
            disabled={setExpiry.isPending}
            onClick={() => confirm(null)}
          >
            Never expire
          </Button>
        )}
      </form>
      {!confirming && <ErrorMessage role="alert" error={setExpiry.error} />}
      {confirming && (
        <Modal
          ref={modal}
          title={
            confirming.expiresAt
              ? `Expire ${memberDisplayName(user)}’s account?`
              : `Stop ${memberDisplayName(user)}’s account from expiring?`
          }
          locked={setExpiry.isPending}
          onClose={() => {
            setConfirming(null)
            if (setExpiry.isError) setExpiry.reset()
          }}
        >
          <div className="mt-4 flex flex-col gap-4">
            <p>
              {confirming.expiresAt
                ? 'The date you chose isn’t in the future, so they will lose all their access now.'
                : 'They will have access until someone sets a new expiry date.'}
            </p>
            <ErrorMessage role="alert" error={setExpiry.error} />
            <div className="flex flex-wrap justify-end gap-2">
              <Button variant="secondary" disabled={setExpiry.isPending} onClick={() => void closeModal(modal.current)}>
                Cancel
              </Button>
              <Button
                className={riskyButtonClassName}
                busy={setExpiry.isPending}
                onClick={() => save(confirming.expiresAt)}
              >
                {confirming.expiresAt ? 'Expire account' : 'Never expire'}
              </Button>
            </div>
          </div>
        </Modal>
      )}
    </div>
  )
}

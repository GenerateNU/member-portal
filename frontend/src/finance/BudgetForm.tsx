import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent, type ReactNode } from 'react'
import {
  createBudgetMutation,
  getNewRequestFormQueryKey,
  listBudgetsQueryKey,
  updateBudgetMutation,
  type Budget,
  type BudgetFields,
} from '../api/client'
import { useBranches } from '../branches'
import { ROLE_LABELS, ROLES_IN_RANK_ORDER } from '../roles'
import { Select } from '../Select'
import { Button } from '../ui/Button'
import { ErrorMessage } from '../ui/ErrorMessage'
import { Field, Input } from '../ui/FormControls'
import { centsFromDollars, dollarsFromCents } from './requests'
import { TeamNameSelect } from './TeamNameSelect'

const BUDGET_TEXT_FIELDS = [
  { name: 'lineItem', label: 'Line item', maxLength: 100 },
  { name: 'code', label: 'Code', maxLength: 40 },
  { name: 'indexCode', label: 'Index code', maxLength: 40 },
] as const

export type SavedBudget = { id: string; branchId: string | null }

type Props = { budget?: Budget; onSaved: (saved: SavedBudget) => void; onClose: () => void }

export function BudgetForm({ budget, onSaved, onClose }: Props) {
  const queryClient = useQueryClient()
  const branches = useBranches()
  const [branchId, setBranchId] = useState(budget?.branchId ?? '')
  const [teamName, setTeamName] = useState(budget?.teamName ?? '')
  const [fields, setFields] = useState({
    minimumRole: budget?.minimumRole ?? 'member',
    lineItem: budget?.lineItem ?? '',
    code: budget?.code ?? '',
    indexCode: budget?.indexCode ?? '',
    active: budget?.active ?? true,
  })
  const [allocation, setAllocation] = useState(dollarsFromCents(budget?.allocatedCents))
  const body: Omit<BudgetFields, '$schema'> = {
    ...fields,
    branchId: branchId || null,
    teamName: teamName || null,
    allocatedCents: centsFromDollars(allocation),
  }
  const hasChanges = !budget || (Object.keys(body) as (keyof typeof body)[]).some((name) => body[name] !== budget[name])

  async function showSavedBudget(saved: SavedBudget) {
    void queryClient.invalidateQueries({ queryKey: getNewRequestFormQueryKey() })
    await queryClient.invalidateQueries({ queryKey: listBudgetsQueryKey() })
    onSaved(saved)
    onClose()
  }
  const create = useMutation({
    ...createBudgetMutation(),
    onSuccess: ({ id }, { body: created }) => showSavedBudget({ id, branchId: created.branchId }),
  })
  const update = useMutation({
    ...updateBudgetMutation(),
    onSuccess: (_, { path, body: updated }) => showSavedBudget({ id: path.budgetId, branchId: updated.branchId }),
  })
  const error = create.error ?? update.error
  const busy = create.isPending || update.isPending

  function submit(e: FormEvent) {
    e.preventDefault()
    if (busy || !hasChanges) return
    if (budget) update.mutate({ path: { budgetId: budget.id }, body })
    else create.mutate({ body })
  }

  return (
    <form
      aria-label={budget ? `Edit ${budget.code}` : 'Add budget'}
      className="flex flex-col gap-6 border border-gray-300 bg-gray-100 p-4"
      onSubmit={submit}
    >
      <FieldGroup legend="Who can charge it" className="sm:grid-cols-3">
        <Field label="Branch">
          <Select
            label="Branch"
            autoFocus
            options={[
              { value: '', label: 'All branches' },
              ...(branches.data?.map((b) => ({ value: b.id, label: b.name })) ?? []),
            ]}
            value={branchId}
            onChange={(id) => {
              setBranchId(id)
              setTeamName('')
            }}
          />
        </Field>
        <Field label="Team">
          <TeamNameSelect branchId={branchId} value={teamName} onChange={setTeamName} />
        </Field>
        <Field label="Lowest role">
          <Select
            label="Lowest role"
            options={ROLES_IN_RANK_ORDER.map((role) => ({ value: role, label: ROLE_LABELS[role] }))}
            value={fields.minimumRole}
            onChange={(minimumRole) => setFields({ ...fields, minimumRole })}
          />
        </Field>
      </FieldGroup>
      <FieldGroup legend="Details" className="sm:grid-cols-2 lg:grid-cols-4">
        {BUDGET_TEXT_FIELDS.map(({ name, label, maxLength }) => (
          <Field key={name} label={label}>
            <Input
              required
              maxLength={maxLength}
              value={fields[name]}
              onChange={(e) => setFields({ ...fields, [name]: e.target.value })}
            />
          </Field>
        ))}
        <Field label="Allocation ($)">
          <Input
            type="number"
            min="0"
            step="0.01"
            inputMode="decimal"
            placeholder="Not tracked"
            value={allocation}
            onChange={(e) => setAllocation(e.target.value)}
          />
        </Field>
      </FieldGroup>
      <ErrorMessage role="alert" error={error} />
      <div className="flex flex-wrap items-center justify-between gap-4 border-t border-gray-300 pt-4">
        <label className="flex cursor-pointer items-center gap-2 font-semibold">
          <input
            type="checkbox"
            className="size-4 accent-blue"
            checked={fields.active}
            onChange={(e) => setFields({ ...fields, active: e.target.checked })}
          />
          Active
        </label>
        <div className="flex gap-2">
          <Button variant="secondary" disabled={busy} onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" busy={busy} disabled={!hasChanges}>
            {budget ? 'Save' : 'Add budget'}
          </Button>
        </div>
      </div>
    </form>
  )
}

function FieldGroup({ legend, className, children }: { legend: string; className: string; children: ReactNode }) {
  return (
    <fieldset className="min-w-0">
      <legend className="mb-2 font-mono text-sm font-bold">{legend}</legend>
      <div className={`grid grid-cols-1 gap-4 ${className}`}>{children}</div>
    </fieldset>
  )
}

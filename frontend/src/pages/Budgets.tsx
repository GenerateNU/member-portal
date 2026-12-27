import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { Navigate } from 'react-router'
import {
  createBudgetMutation,
  errorMessage,
  getNewRequestFormQueryKey,
  getFinanceSettingsOptions,
  getFinanceSettingsQueryKey,
  listBudgetsOptions,
  listBudgetsQueryKey,
  saveFinanceSettingsMutation,
  updateBudgetMutation,
  type Budget,
  type FinanceSettings,
} from '../api/client'
import { canViewFinance, holdsModifier } from '../capabilities'
import { centsFromDollars, dollarsFromCents, formatCents, formatDateOnly } from '../finance/requests'
import { SkeletonGroup, SkeletonLine } from '../Skeleton'
import { BackButton } from '../ui/BackButton'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { Chip } from '../ui/Chip'
import { ErrorText, Field, Input, Textarea } from '../ui/FormControls'
import { PageHeading, SectionHeading } from '../ui/Heading'
import { Page } from '../ui/Page'
import { useAuth } from '../useAuth'

export function Budgets() {
  const { state } = useAuth()
  const allowed = state.status === 'signed-in' && canViewFinance(state.user)
  const budgets = useQuery({ ...listBudgetsOptions(), enabled: allowed })
  const settings = useQuery({ ...getFinanceSettingsOptions(), enabled: allowed })
  const [editing, setEditing] = useState<number | 'new' | null>(null)

  if (state.status !== 'signed-in') return null
  if (!allowed) return <Navigate to="/" replace />
  const canEdit = holdsModifier(state.user, 'finance_dashboard', 'manage_budgets')
  const branches = [...new Set(budgets.data?.map((b) => b.branch))].sort()

  return (
    <Page className="max-w-5xl">
      <BackButton to="/finance" label="Back to finance" />
      {canEdit && settings.data && <SettingsCard settings={settings.data} />}
      <Card>
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div>
            <PageHeading>Budgets</PageHeading>
            {settings.data && (
              <p className="text-gray-500">Counting requests since {formatDateOnly(settings.data.spendingSince)}</p>
            )}
          </div>
          {canEdit && editing !== 'new' && <Button onClick={() => setEditing('new')}>Add budget</Button>}
        </div>
        {editing === 'new' && <BudgetForm onClose={() => setEditing(null)} />}
        {budgets.error && <ErrorText>{errorMessage(budgets.error)}</ErrorText>}
        {budgets.isPending && (
          <SkeletonGroup label="Loading budgets">
            <SkeletonLine width="60%" />
            <SkeletonLine width="50%" />
          </SkeletonGroup>
        )}
        {branches.map((branch) => (
          <section key={branch} className="mt-2">
            <SectionHeading>{branch}</SectionHeading>
            <ul className="border-t border-gray-200">
              {budgets.data
                ?.filter((b) => b.branch === branch)
                .map((b) => (
                  <li key={b.id} className="border-b border-gray-200 py-3">
                    {editing === b.id ? (
                      <BudgetForm budget={b} onClose={() => setEditing(null)} />
                    ) : (
                      <BudgetRow budget={b} onEdit={canEdit ? () => setEditing(b.id) : undefined} />
                    )}
                  </li>
                ))}
            </ul>
          </section>
        ))}
      </Card>
    </Page>
  )
}

function BudgetRow({ budget, onEdit }: { budget: Budget; onEdit?: () => void }) {
  const remaining = budget.allocatedCents === null ? null : budget.allocatedCents - budget.committedCents
  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
      <div className="min-w-0 grow basis-56 leading-[1.3]">
        <p className="font-semibold">
          {budget.team} · {budget.lineItem}
        </p>
        <p className="text-sm/[1.3] text-gray-500">
          {budget.code} · index {budget.indexCode}
        </p>
      </div>
      {budget.restricted && <Chip>Restricted</Chip>}
      {!budget.active && <Chip>Inactive</Chip>}
      <div className="text-right leading-[1.3]">
        <p className={remaining !== null && remaining < 0 ? 'font-semibold text-red-700' : 'font-semibold'}>
          {remaining === null
            ? `${formatCents(budget.committedCents)} spent`
            : remaining < 0
              ? `${formatCents(-remaining)} over`
              : `${formatCents(remaining)} left`}
        </p>
        <p className="text-sm/[1.3] text-gray-500">
          {budget.allocatedCents !== null &&
            `${formatCents(budget.committedCents)} of ${formatCents(budget.allocatedCents)} spent`}
          {budget.allocatedCents !== null && budget.pendingCents > 0 && ' · '}
          {budget.pendingCents > 0 && `${formatCents(budget.pendingCents)} pending`}
        </p>
      </div>
      {onEdit && (
        <Button variant="secondary" size="small" aria-label={`Edit ${budget.code}`} onClick={onEdit}>
          Edit
        </Button>
      )}
    </div>
  )
}

const BUDGET_TEXT_FIELDS = [
  ['branch', 'Branch'],
  ['team', 'Team'],
  ['lineItem', 'Line item'],
  ['code', 'Code'],
  ['indexCode', 'Index code'],
] as const

function BudgetForm({ budget, onClose }: { budget?: Budget; onClose: () => void }) {
  const queryClient = useQueryClient()
  const [fields, setFields] = useState({
    branch: budget?.branch ?? '',
    team: budget?.team ?? '',
    lineItem: budget?.lineItem ?? '',
    code: budget?.code ?? '',
    indexCode: budget?.indexCode ?? '',
    restricted: budget?.restricted ?? false,
    active: budget?.active ?? true,
  })
  const [allocation, setAllocation] = useState(dollarsFromCents(budget?.allocatedCents))

  async function onSuccess() {
    void queryClient.invalidateQueries({ queryKey: getNewRequestFormQueryKey() })
    await queryClient.invalidateQueries({ queryKey: listBudgetsQueryKey() })
    onClose()
  }
  const create = useMutation({ ...createBudgetMutation(), onSuccess })
  const update = useMutation({ ...updateBudgetMutation(), onSuccess })
  const error = create.error ?? update.error

  function submit(e: FormEvent) {
    e.preventDefault()
    const body = { ...fields, allocatedCents: centsFromDollars(allocation) }
    if (budget) update.mutate({ path: { budgetId: budget.id }, body })
    else create.mutate({ body })
  }

  return (
    <form className="flex flex-col gap-4 bg-gray-100 p-4" onSubmit={submit}>
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 md:grid-cols-3">
        {BUDGET_TEXT_FIELDS.map(([name, label]) => (
          <Field key={name} label={label}>
            <Input
              required
              maxLength={40}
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
      </div>
      <div className="flex flex-wrap gap-4">
        <label className="flex items-center gap-2">
          <input
            type="checkbox"
            className="accent-blue"
            checked={fields.active}
            onChange={(e) => setFields({ ...fields, active: e.target.checked })}
          />
          Members can charge it
        </label>
        <label className="flex items-center gap-2">
          <input
            type="checkbox"
            className="accent-blue"
            checked={fields.restricted}
            onChange={(e) => setFields({ ...fields, restricted: e.target.checked })}
          />
          Restricted
        </label>
      </div>
      <div className="flex gap-2">
        <Button type="submit" busy={create.isPending || update.isPending}>
          Save
        </Button>
        <Button variant="secondary" onClick={onClose}>
          Close
        </Button>
      </div>
      {error && <ErrorText>{errorMessage(error)}</ErrorText>}
    </form>
  )
}

function SettingsCard({ settings }: { settings: FinanceSettings }) {
  const queryClient = useQueryClient()
  const [draft, setDraft] = useState<Partial<FinanceSettings>>({})
  const { orderNotice, voucherSupervisor, spendingSince } = { ...settings, ...draft }
  const save = useMutation({
    ...saveFinanceSettingsMutation(),
    onSuccess: async () => {
      void queryClient.invalidateQueries({ queryKey: getNewRequestFormQueryKey() })
      void queryClient.invalidateQueries({ queryKey: listBudgetsQueryKey() })
      await queryClient.invalidateQueries({ queryKey: getFinanceSettingsQueryKey() })
      setDraft({})
    },
  })

  function submit(e: FormEvent) {
    e.preventDefault()
    save.mutate({ body: { orderNotice, voucherSupervisor, spendingSince } })
  }

  return (
    <Card>
      <SectionHeading>Settings</SectionHeading>
      <form className="flex flex-col gap-4" onSubmit={submit}>
        <Field label="Order notice" hint="Shown on the order form, such as when orders are placed.">
          <Textarea
            rows={2}
            maxLength={500}
            value={orderNotice}
            onChange={(e) => setDraft({ ...draft, orderNotice: e.target.value })}
          />
        </Field>
        <div className="flex flex-wrap gap-4">
          <Field label="Voucher supervisor">
            <Input
              maxLength={200}
              value={voucherSupervisor}
              onChange={(e) => setDraft({ ...draft, voucherSupervisor: e.target.value })}
            />
          </Field>
          <Field label="Count spending since" hint="Move this to the start of each new term.">
            <Input
              type="date"
              required
              value={spendingSince}
              onChange={(e) => setDraft({ ...draft, spendingSince: e.target.value })}
            />
          </Field>
        </div>
        <div>
          <Button type="submit" busy={save.isPending} disabled={Object.keys(draft).length === 0}>
            Save settings
          </Button>
        </div>
        {save.error && <ErrorText>{errorMessage(save.error)}</ErrorText>}
      </form>
    </Card>
  )
}

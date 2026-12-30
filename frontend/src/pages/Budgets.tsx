import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Navigate } from 'react-router'
import { getFinanceSettingsOptions, listBudgetsOptions } from '../api/client'
import { canViewFinance, holdsModifier } from '../capabilities'
import { BranchBudgets } from '../finance/BranchBudgets'
import { BudgetForm, type SavedBudget } from '../finance/BudgetForm'
import { FinanceSettingsCard } from '../finance/FinanceSettingsCard'
import { useBudgetFormToggle } from '../finance/useBudgetFormToggle'
import { SkeletonGroup, SkeletonLine } from '../Skeleton'
import { BackButton } from '../ui/BackButton'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { Collapsible } from '../ui/Collapsible'
import { ErrorMessage } from '../ui/ErrorMessage'
import { PageHeading, SectionHeading } from '../ui/Heading'
import { Page } from '../ui/Page'
import { useAuth } from '../useAuth'

export function Budgets() {
  const { state } = useAuth()
  const allowed = state.status === 'signed-in' && canViewFinance(state.user)
  const budgets = useQuery({ ...listBudgetsOptions(), enabled: allowed })
  const settings = useQuery({ ...getFinanceSettingsOptions(), enabled: allowed })
  const addForm = useBudgetFormToggle()
  const [collapsedBranchIds, setCollapsedBranchIds] = useState<(string | null)[]>([])
  const [savedBudgetId, setSavedBudgetId] = useState<number | null>(null)

  if (state.status !== 'signed-in') return null
  if (!allowed) return <Navigate to="/" replace />
  const canEdit = holdsModifier(state.user, 'finance_dashboard', 'manage_budgets')
  const branches = [...new Map(budgets.data?.map((b) => [b.branchId, b.branch]))].sort(([, a], [, b]) =>
    a < b ? -1 : 1,
  )

  function toggleBranch(branchId: string | null) {
    setCollapsedBranchIds((ids) => (ids.includes(branchId) ? ids.filter((id) => id !== branchId) : [...ids, branchId]))
  }

  function revealSavedBudget({ id, branchId }: SavedBudget) {
    setCollapsedBranchIds((ids) => ids.filter((collapsedId) => collapsedId !== branchId))
    setSavedBudgetId(id)
  }

  return (
    <Page className="max-w-5xl">
      <BackButton to="/finance" label="Back to finance" />
      {settings.data?.budgetCodeGuide && (
        <Card>
          <SectionHeading>Budget codes</SectionHeading>
          <p className="text-sm whitespace-pre-line">{settings.data.budgetCodeGuide}</p>
        </Card>
      )}
      {canEdit && settings.data && <FinanceSettingsCard settings={settings.data} />}
      <Card>
        <div>
          <div className="flex flex-wrap items-start justify-between gap-4">
            <PageHeading>Budgets</PageHeading>
            {canEdit && (
              <Button ref={addForm.openButtonRef} className={addForm.isOpen ? 'invisible' : ''} onClick={addForm.open}>
                Add budget
              </Button>
            )}
          </div>
          <Collapsible open={addForm.isOpen}>
            {addForm.timesOpened > 0 && (
              <div className="pt-4">
                <BudgetForm key={addForm.timesOpened} onSaved={revealSavedBudget} onClose={addForm.close} />
              </div>
            )}
          </Collapsible>
        </div>
        <ErrorMessage role="alert" error={budgets.error} />
        {budgets.isPending && (
          <SkeletonGroup label="Loading budgets">
            <SkeletonLine width="60%" />
            <SkeletonLine width="50%" />
          </SkeletonGroup>
        )}
        {branches.map(([branchId, branchName]) => (
          <BranchBudgets
            key={branchId}
            branchId={branchId}
            branchName={branchName}
            budgets={budgets.data?.filter((b) => b.branchId === branchId) ?? []}
            open={!collapsedBranchIds.includes(branchId)}
            onToggle={() => toggleBranch(branchId)}
            canEdit={canEdit}
            savedBudgetId={savedBudgetId}
            onSaved={revealSavedBudget}
            onSavedHighlightEnd={() => setSavedBudgetId(null)}
          />
        ))}
      </Card>
    </Page>
  )
}

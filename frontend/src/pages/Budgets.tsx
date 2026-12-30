import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Navigate } from 'react-router'
import { getFinanceSettingsOptions, listBudgetsOptions } from '../api/client'
import { canViewFinance, holdsModifier } from '../capabilities'
import { BranchBudgets } from '../finance/BranchBudgets'
import { FinanceSettingsCard } from '../finance/FinanceSettingsCard'
import { SkeletonGroup, SkeletonLine } from '../Skeleton'
import { BackButton } from '../ui/BackButton'
import { Card } from '../ui/Card'
import { ErrorMessage } from '../ui/ErrorMessage'
import { PageHeading, SectionHeading } from '../ui/Heading'
import { Page } from '../ui/Page'
import { useAuth } from '../useAuth'

export function Budgets() {
  const { state } = useAuth()
  const allowed = state.status === 'signed-in' && canViewFinance(state.user)
  const budgets = useQuery({ ...listBudgetsOptions(), enabled: allowed })
  const settings = useQuery({ ...getFinanceSettingsOptions(), enabled: allowed })
  const [collapsedBranchIds, setCollapsedBranchIds] = useState<(string | null)[]>([])

  if (state.status !== 'signed-in') return null
  if (!allowed) return <Navigate to="/" replace />
  const canEdit = holdsModifier(state.user, 'finance_dashboard', 'manage_budgets')
  const branches = [...new Map(budgets.data?.map((b) => [b.branchId, b.branch]))].sort(([, a], [, b]) =>
    a < b ? -1 : 1,
  )

  function toggleBranch(branchId: string | null) {
    setCollapsedBranchIds((ids) => (ids.includes(branchId) ? ids.filter((id) => id !== branchId) : [...ids, branchId]))
  }

  return (
    <Page className="max-w-5xl">
      <BackButton to="/" label="Back to home" />
      {settings.data?.budgetCodeGuide && (
        <Card>
          <SectionHeading>Budget codes</SectionHeading>
          <p className="text-sm whitespace-pre-line">{settings.data.budgetCodeGuide}</p>
        </Card>
      )}
      {canEdit && settings.data && <FinanceSettingsCard settings={settings.data} />}
      <Card>
        <PageHeading>Budgets</PageHeading>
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
          />
        ))}
      </Card>
    </Page>
  )
}

import { useQuery } from '@tanstack/react-query'
import { listTeamsOptions, type Budget } from '../api/client'
import { ROLE_LABELS } from '../roles'
import { Chip } from '../ui/Chip'
import { formatCents } from './requests'

export function BudgetItem({ budget }: { budget: Budget }) {
  const teams = useQuery(listTeamsOptions())
  const hasUnknownTeam =
    budget.teamName !== null &&
    teams.data?.some((t) => t.branch === budget.branchId && t.name.toLowerCase() === budget.teamName?.toLowerCase()) ===
      false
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
      {budget.minimumRole !== 'member' && <Chip>{ROLE_LABELS[budget.minimumRole]} and above</Chip>}
      {hasUnknownTeam && <Chip>No such team</Chip>}
      {!budget.active && <Chip>Inactive</Chip>}
      <div className="text-right leading-[1.3]">
        <p className={remaining !== null && remaining < 0 ? 'font-semibold text-error' : 'font-semibold'}>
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
    </div>
  )
}

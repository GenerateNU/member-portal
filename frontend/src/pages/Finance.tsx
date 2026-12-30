import { useMutation, useQueries, useQuery } from '@tanstack/react-query'
import { DownloadIcon, SettingsIcon, SlidersHorizontalIcon } from 'lucide-react'
import { useState } from 'react'
import { Link, Navigate, useSearchParams } from 'react-router'
import { twMerge } from 'tailwind-merge'
import { countFinanceRequestsOptions, errorMessage, exportFinanceRequests, listBudgetsOptions } from '../api/client'
import { canViewFinance } from '../capabilities'
import { FinanceRequestList } from '../finance/FinanceRequestList'
import { REQUEST_STATUS_LABELS, type RequestKind, type RequestStatus } from '../finance/requests'
import { useIsLoadingFinanceRequests } from '../finance/useIsLoadingFinanceRequests'
import { SingleSelect, type SingleSelectOption } from '../SingleSelect'
import { Button } from '../ui/Button'
import { buttonClassName } from '../ui/buttonClassName'
import { Card } from '../ui/Card'
import { ErrorText } from '../ui/FormControls'
import { PageHeading } from '../ui/Heading'
import { Page } from '../ui/Page'
import { SearchInput } from '../ui/SearchInput'
import { useAuth } from '../useAuth'
import { useDebounced } from '../hooks/useDebounced'

type FinanceStage = {
  name: string
  label: string
  empty: string
  statuses: RequestStatus[]
  kind?: RequestKind
}

const FINANCE_STAGES: FinanceStage[] = [
  { name: 'review', label: 'To review', empty: 'Nothing to review.', statuses: ['pending_review', 'in_review'] },
  { name: 'order', label: 'To order', empty: 'Nothing to order.', statuses: ['approved'], kind: 'order' },
  { name: 'receive', label: 'To receive', empty: 'Nothing to receive.', statuses: ['ordered'], kind: 'order' },
  { name: 'pay', label: 'To pay', empty: 'Nothing to pay.', statuses: ['approved'], kind: 'reimbursement' },
]

const STATUS_GROUPS: Record<string, { label: string; statuses: RequestStatus[]; archived?: 'only' | 'include' }> = {
  any: { label: 'Any status', statuses: [] },
  open: {
    label: 'All open',
    statuses: ['pending_review', 'missing_receipt', 'in_review', 'approved', 'ordered'],
  },
  archived: { label: 'Archived', statuses: [], archived: 'only' },
  everything: { label: 'Including archived', statuses: [], archived: 'include' },
}

const DEFAULT_STATUS_FILTER = 'any'

const STATUS_FILTER_OPTIONS = [
  ...Object.entries(STATUS_GROUPS).map(([value, group]) => ({ value, label: group.label })),
  ...Object.entries(REQUEST_STATUS_LABELS).map(([value, label]) => ({ value, label })),
]

const KIND_FILTER_OPTIONS: SingleSelectOption<RequestKind | ''>[] = [
  { value: '', label: 'Any type' },
  { value: 'order', label: 'Orders' },
  { value: 'reimbursement', label: 'Reimbursements' },
]

function statusesForFilter(filter: string): RequestStatus[] {
  return STATUS_GROUPS[filter]?.statuses ?? (filter in REQUEST_STATUS_LABELS ? [filter as RequestStatus] : [])
}

export function Finance() {
  const { state } = useAuth()
  const [params, setParams] = useSearchParams()
  const [search, setSearch] = useState('')
  const debouncedSearch = useDebounced(search.trim(), 250)
  const loadingRequests = useIsLoadingFinanceRequests()
  const searching = search.trim() !== debouncedSearch || (search !== '' && loadingRequests)
  const allowed = state.status === 'signed-in' && canViewFinance(state.user)
  const budgets = useQuery({ ...listBudgetsOptions(), enabled: allowed })

  const showingAll = params.get('stage') === 'all'
  const stage = showingAll
    ? undefined
    : (FINANCE_STAGES.find((s) => s.name === params.get('stage')) ?? FINANCE_STAGES[0]!)
  const statusFilter = (showingAll && params.get('status')) || DEFAULT_STATUS_FILTER
  const kindFilter = stage?.kind ? undefined : ((params.get('kind') || undefined) as RequestKind | undefined)
  const branch = params.get('branch') || undefined
  const appliedFilterCount = [statusFilter !== DEFAULT_STATUS_FILTER, kindFilter, branch].filter(Boolean).length
  const stageCounts = useQueries({
    queries: FINANCE_STAGES.map(({ kind, statuses }) => ({
      ...countFinanceRequestsOptions({ query: { kind, status: statuses, branch } }),
      enabled: allowed,
    })),
  })
  const [showingFilters, setShowingFilters] = useState(appliedFilterCount > 0)
  const statuses = stage?.statuses ?? statusesForFilter(statusFilter)
  const filters = {
    kind: stage?.kind ?? kindFilter,
    branch,
    status: statuses.length ? statuses : undefined,
    q: debouncedSearch || undefined,
    archived: stage ? undefined : STATUS_GROUPS[statusFilter]?.archived,
  }

  const exportCsv = useMutation({
    mutationFn: async () => {
      const { data } = await exportFinanceRequests({ query: filters, parseAs: 'blob', throwOnError: true })
      const url = URL.createObjectURL(data as Blob)
      const link = document.createElement('a')
      link.href = url
      link.download = `finance-requests-${new Date().toLocaleDateString('en-CA')}.csv`
      link.click()
      setTimeout(() => URL.revokeObjectURL(url), 60_000)
    },
  })

  if (state.status !== 'signed-in') return null
  if (!allowed) return <Navigate to="/" replace />

  function setFilter(name: string, value: string) {
    setParams(
      (current) => {
        const next = new URLSearchParams(current)
        if (value) next.set(name, value)
        else next.delete(name)
        return next
      },
      { replace: true },
    )
  }

  return (
    <Page className="max-w-5xl">
      <Card>
        <div className="flex items-center justify-between gap-4">
          <PageHeading>Finance</PageHeading>
          <div className="flex flex-none gap-2">
            <Button
              variant="secondary"
              className="p-2"
              aria-label="Export CSV"
              title="Export CSV"
              busy={exportCsv.isPending}
              onClick={() => exportCsv.mutate()}
            >
              <DownloadIcon />
            </Button>
            <Link
              to="/finance/budgets"
              className={`${buttonClassName({ variant: 'secondary' })} p-2!`}
              aria-label="Budgets and settings"
              title="Budgets and settings"
            >
              <SettingsIcon />
            </Link>
          </div>
        </div>
        {exportCsv.error && <ErrorText>{errorMessage(exportCsv.error)}</ErrorText>}
        <nav aria-label="Stages" className="flex flex-wrap border-b border-gray-200">
          {[...FINANCE_STAGES, { name: 'all', label: 'All' }].map(({ name, label }, index) => {
            const stageCount = stageCounts[index]?.data
            const isSelected = name === (stage?.name ?? 'all')
            return (
              <Link
                key={name}
                to={{ search: `?${new URLSearchParams({ stage: name, ...(branch && { branch }) })}` }}
                replace
                aria-current={isSelected ? 'page' : undefined}
                className={twMerge(
                  'flex-none border-b-4 border-transparent px-3 py-2 font-mono text-sm font-bold text-gray-500 hover:text-ink focus-visible:-outline-offset-2',
                  isSelected && 'border-blue text-ink',
                )}
              >
                {label}
                {!!stageCount?.count && (
                  <span className="ml-2 rounded-full bg-gray-100 px-2 py-0.5 text-xs text-ink">
                    {stageCount.count}
                    {stageCount.more && '+'}
                  </span>
                )}
              </Link>
            )
          })}
        </nav>
        <div className="flex gap-2">
          <SearchInput
            className="min-w-0 grow"
            label="Search requests"
            placeholder="Search by item, person, budget or number"
            value={search}
            onChange={setSearch}
            searching={searching}
          />
          <Button
            variant={showingFilters ? 'primary' : 'secondary'}
            className="flex-none p-2"
            aria-label={appliedFilterCount > 0 ? `Filters, ${appliedFilterCount} applied` : 'Filters'}
            aria-expanded={showingFilters}
            title={showingFilters ? 'Hide filters' : 'Show filters'}
            onClick={() => setShowingFilters(!showingFilters)}
          >
            <SlidersHorizontalIcon />
            {appliedFilterCount > 0 && appliedFilterCount}
          </Button>
        </div>
        {showingFilters && (
          <div className="grid gap-2 sm:grid-cols-3">
            {showingAll && (
              <SingleSelect
                label="Status"
                options={STATUS_FILTER_OPTIONS}
                value={statusFilter}
                onChange={(value) => setFilter('status', value)}
              />
            )}
            {!stage?.kind && (
              <SingleSelect
                label="Type"
                options={KIND_FILTER_OPTIONS}
                value={kindFilter ?? ''}
                onChange={(value) => setFilter('kind', value)}
              />
            )}
            <SingleSelect
              label="Branch"
              options={[
                { value: '', label: 'Any branch' },
                ...[...new Set(budgets.data?.map((b) => b.branch))]
                  .sort()
                  .map((name) => ({ value: name, label: name })),
              ]}
              value={branch ?? ''}
              onChange={(value) => setFilter('branch', value)}
            />
          </div>
        )}
        <FinanceRequestList
          filters={{ scope: 'all', ...filters }}
          showRequester
          empty={
            debouncedSearch
              ? `Nothing matches “${debouncedSearch}”.`
              : appliedFilterCount > 0
                ? 'Nothing matches these filters.'
                : (stage?.empty ?? 'No requests yet.')
          }
        />
      </Card>
    </Page>
  )
}

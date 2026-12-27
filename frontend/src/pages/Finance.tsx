import { useMutation, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Link, Navigate, useSearchParams } from 'react-router'
import { errorMessage, exportFinanceRequests, listBudgetsOptions } from '../api/client'
import { canViewFinance } from '../capabilities'
import { FinanceRequestList } from '../finance/FinanceRequestList'
import { REQUEST_STATUS_LABELS, type RequestKind, type RequestStatus } from '../finance/requests'
import { Button } from '../ui/Button'
import { buttonClassName } from '../ui/buttonClassName'
import { Card } from '../ui/Card'
import { ErrorText, Input, Select } from '../ui/FormControls'
import { PageHeading } from '../ui/Heading'
import { Page } from '../ui/Page'
import { useAuth } from '../useAuth'
import { useDebounced } from '../hooks/useDebounced'

const STATUS_GROUPS: Record<string, { label: string; statuses: RequestStatus[]; archived?: 'only' | 'include' }> = {
  review: { label: 'Needs review', statuses: ['pending_review', 'in_review'] },
  open: {
    label: 'All open',
    statuses: ['pending_review', 'missing_receipt', 'in_review', 'approved', 'ordered'],
  },
  any: { label: 'Any status', statuses: [] },
  archived: { label: 'Archived', statuses: [], archived: 'only' },
  everything: { label: 'Everything, with archived', statuses: [], archived: 'include' },
}

function statusesForFilter(filter: string): RequestStatus[] {
  return STATUS_GROUPS[filter]?.statuses ?? (filter in REQUEST_STATUS_LABELS ? [filter as RequestStatus] : [])
}

export function Finance() {
  const { state } = useAuth()
  const [params, setParams] = useSearchParams()
  const [search, setSearch] = useState('')
  const debouncedSearch = useDebounced(search.trim(), 250)
  const allowed = state.status === 'signed-in' && canViewFinance(state.user)
  const budgets = useQuery({ ...listBudgetsOptions(), enabled: allowed })

  const statusFilter = params.get('status') ?? 'review'
  const kind = (params.get('kind') || undefined) as RequestKind | undefined
  const branch = params.get('branch') || undefined
  const statuses = statusesForFilter(statusFilter)
  const filters = {
    kind,
    branch,
    status: statuses.length ? statuses : undefined,
    q: debouncedSearch || undefined,
    archived: STATUS_GROUPS[statusFilter]?.archived,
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
        <div className="flex flex-wrap items-start justify-between gap-4">
          <PageHeading>Finance</PageHeading>
          <div className="flex flex-wrap gap-2">
            <Link to="/finance/budgets" className={buttonClassName({ variant: 'secondary' })}>
              Budgets and settings
            </Link>
            <Button variant="secondary" busy={exportCsv.isPending} onClick={() => exportCsv.mutate()}>
              Export CSV
            </Button>
          </div>
        </div>
        {exportCsv.error && <ErrorText>{errorMessage(exportCsv.error)}</ErrorText>}
        <div className="flex flex-wrap gap-2">
          <Input
            className="grow basis-56"
            type="search"
            aria-label="Search requests"
            placeholder="Search by item, person, budget or number"
            maxLength={100}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
          <Select aria-label="Status" value={statusFilter} onChange={(e) => setFilter('status', e.target.value)}>
            {Object.entries(STATUS_GROUPS).map(([value, group]) => (
              <option key={value} value={value}>
                {group.label}
              </option>
            ))}
            {Object.entries(REQUEST_STATUS_LABELS).map(([value, label]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </Select>
          <Select aria-label="Type" value={kind ?? ''} onChange={(e) => setFilter('kind', e.target.value)}>
            <option value="">Any type</option>
            <option value="order">Orders</option>
            <option value="reimbursement">Reimbursements</option>
          </Select>
          <Select aria-label="Branch" value={branch ?? ''} onChange={(e) => setFilter('branch', e.target.value)}>
            <option value="">Any branch</option>
            {[...new Set(budgets.data?.map((b) => b.branch))].sort().map((name) => (
              <option key={name}>{name}</option>
            ))}
          </Select>
        </div>
        <FinanceRequestList
          filters={{ scope: 'all', ...filters }}
          showRequester
          empty="Nothing matches these filters."
        />
      </Card>
    </Page>
  )
}

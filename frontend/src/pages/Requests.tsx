import { ArchiveIcon, PlusIcon, UsersIcon } from 'lucide-react'
import { useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { canViewAllOrders } from '../capabilities'
import { FinanceRequestList } from '../finance/FinanceRequestList'
import { useIsLoadingFinanceRequests } from '../finance/useIsLoadingFinanceRequests'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { PageHeading, SectionHeading } from '../ui/Heading'
import { Page } from '../ui/Page'
import { SearchInput } from '../ui/SearchInput'
import { useAuth } from '../useAuth'
import { useDebounced } from '../hooks/useDebounced'

export function Requests() {
  const { state } = useAuth()
  const [params, setParams] = useSearchParams()
  const [search, setSearch] = useState('')
  const debouncedSearch = useDebounced(search.trim(), 250)
  const loadingRequests = useIsLoadingFinanceRequests()
  const searching = search.trim() !== debouncedSearch || (search !== '' && loadingRequests)
  if (state.status !== 'signed-in') return null

  const canSwitch = canViewAllOrders(state.user)
  const showingArchived = params.has('archived')
  const showingAllOrders = canSwitch && params.get('show') === 'all-orders'

  return (
    <Page>
      <PageHeading>FinOps</PageHeading>
      <div className="grid gap-4 sm:grid-cols-2">
        <NewRequestLink to="/requests/new/reimbursement" title="New reimbursement" />
        <NewRequestLink to="/requests/new/order" title="New order" />
      </div>
      <Card>
        <div className="flex items-center justify-between gap-4">
          <SectionHeading>
            {showingAllOrders
              ? showingArchived
                ? 'All archived orders'
                : 'All orders'
              : showingArchived
                ? 'Your archived requests'
                : 'Your requests'}
          </SectionHeading>
          <div className="flex flex-none gap-2">
            {canSwitch && (
              <Button
                variant={showingAllOrders ? 'primary' : 'secondary'}
                className="p-2"
                aria-label="Show all orders"
                aria-pressed={showingAllOrders}
                title={showingAllOrders ? 'Show your requests' : 'Show all orders'}
                onClick={() => setParams(showingAllOrders ? {} : { show: 'all-orders' })}
              >
                <UsersIcon />
              </Button>
            )}
            <Button
              variant={showingArchived ? 'primary' : 'secondary'}
              className="p-2"
              aria-label="Show archived"
              aria-pressed={showingArchived}
              title={showingArchived ? 'Hide archived' : 'Show archived'}
              onClick={() =>
                setParams({
                  ...(showingAllOrders && { show: 'all-orders' }),
                  ...(!showingArchived && { archived: 'only' }),
                })
              }
            >
              <ArchiveIcon />
            </Button>
          </div>
        </div>
        <SearchInput
          label="Search requests"
          placeholder="Search by item, vendor, team or number"
          value={search}
          onChange={setSearch}
          searching={searching}
        />
        <FinanceRequestList
          filters={{
            scope: showingAllOrders ? 'orders' : 'mine',
            q: debouncedSearch || undefined,
            archived: showingArchived ? 'only' : undefined,
          }}
          showRequester={showingAllOrders}
          empty={
            debouncedSearch
              ? `Nothing matches “${debouncedSearch}”.`
              : showingArchived
                ? 'Nothing archived.'
                : 'No requests yet.'
          }
        />
      </Card>
    </Page>
  )
}

function NewRequestLink({ to, title }: { to: string; title: string }) {
  return (
    <Link
      to={to}
      className="flex items-center justify-between gap-4 border border-ink bg-ink p-6 font-mono text-xl leading-tight font-bold tracking-tight text-white transition-colors duration-120 hover:border-blue hover:bg-blue"
    >
      {title}
      <PlusIcon className="flex-none text-yellow" />
    </Link>
  )
}

import { useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { canViewAllOrders } from '../capabilities'
import { FinanceRequestList } from '../finance/FinanceRequestList'
import { PlusIcon } from '../icons'
import { Button } from '../ui/Button'
import { buttonClassName } from '../ui/buttonClassName'
import { Card } from '../ui/Card'
import { Input } from '../ui/FormControls'
import { PageHeading } from '../ui/Heading'
import { Page } from '../ui/Page'
import { useAuth } from '../useAuth'
import { useDebounced } from '../hooks/useDebounced'

export function Requests() {
  const { state } = useAuth()
  const [params, setParams] = useSearchParams()
  const [search, setSearch] = useState('')
  const debouncedSearch = useDebounced(search.trim(), 250)
  if (state.status !== 'signed-in') return null

  const canSwitch = canViewAllOrders(state.user)
  const showingArchived = params.has('archived')
  const showingAllOrders = canSwitch && params.get('show') === 'all-orders'

  return (
    <Page>
      <Card>
        <PageHeading>
          {(showingArchived ? 'Archived: ' : '') + (showingAllOrders ? 'All orders' : 'My requests')}
        </PageHeading>
        <div className="flex flex-wrap gap-2">
          <Link to="/requests/new/order" className={buttonClassName()}>
            <PlusIcon width={16} height={16} />
            Order
          </Link>
          <Link to="/requests/new/reimbursement" className={buttonClassName()}>
            <PlusIcon width={16} height={16} />
            Reimbursement
          </Link>
          {canSwitch && (
            <Button variant="secondary" onClick={() => setParams(showingAllOrders ? {} : { show: 'all-orders' })}>
              {showingAllOrders ? 'Show my requests' : 'Show all orders'}
            </Button>
          )}
          <Button
            variant="secondary"
            onClick={() =>
              setParams({
                ...(showingAllOrders && { show: 'all-orders' }),
                ...(!showingArchived && { archived: 'only' }),
              })
            }
          >
            {showingArchived ? 'Hide archived' : 'Show archived'}
          </Button>
        </div>
        <Input
          type="search"
          aria-label="Search requests"
          placeholder="Search by item, vendor, team or number"
          maxLength={100}
          value={search}
          onChange={(e) => setSearch(e.target.value)}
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

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate } from 'react-router'
import { createOrderMutation, getNewRequestFormOptions } from '../api/client'
import { OrderForm } from '../finance/OrderForm'
import { rememberBudget } from '../finance/rememberedBudget'
import { showUpdatedRequest } from '../finance/requests'
import { BackButton } from '../ui/BackButton'
import { Card } from '../ui/Card'
import { PageHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'
import { textLinkClassName } from '../ui/sharedClassNames'

export function NewOrder() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const options = useQuery(getNewRequestFormOptions())
  const create = useMutation({
    ...createOrderMutation(),
    onSuccess: (order) => {
      rememberBudget(String(order.budget.id))
      showUpdatedRequest(queryClient, order)
      void navigate(`/requests/${order.id}`, { replace: true })
    },
  })

  return (
    <Page>
      <BackButton to="/requests" label="Back to FinOps" />
      <Card>
        <div>
          <PageHeading>New order</PageHeading>
          <p className="text-gray-500">
            Already paid for it?{' '}
            <Link to="/requests/new/reimbursement" replace className={textLinkClassName}>
              Request a reimbursement
            </Link>
          </p>
        </div>
        {options.data?.orderNotice && <Notice className="whitespace-pre-line">{options.data.orderNotice}</Notice>}
        <OrderForm
          submitLabel="Submit order"
          isPending={create.isPending}
          error={create.error}
          onSubmit={(body) => create.mutate({ body })}
        />
      </Card>
    </Page>
  )
}

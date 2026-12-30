import { useMutation, useQuery } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { createOrderMutation, getNewRequestFormOptions } from '../api/client'
import { OrderForm } from '../finance/OrderForm'
import { rememberBudget } from '../finance/rememberedBudget'
import { useShowUpdatedRequest } from '../finance/useShowUpdatedRequest'
import { BackButton } from '../ui/BackButton'
import { Card } from '../ui/Card'
import { PageHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'

export function NewOrder() {
  const navigate = useNavigate()
  const showUpdatedRequest = useShowUpdatedRequest()
  const newRequestForm = useQuery(getNewRequestFormOptions())
  const create = useMutation({
    ...createOrderMutation(),
    onSuccess: (order) => {
      rememberBudget(String(order.budget.id))
      showUpdatedRequest(order)
    },
  })

  return (
    <Page>
      <BackButton to="/requests" label="Back to FinOps" />
      <Card>
        <PageHeading>New order</PageHeading>
        {newRequestForm.data?.orderNotice && (
          <Notice className="whitespace-pre-line">{newRequestForm.data.orderNotice}</Notice>
        )}
        <OrderForm
          submitLabel="Submit order"
          isPending={create.isPending}
          error={create.error}
          onSubmit={(body) =>
            create.mutate({ body }, { onSuccess: (order) => void navigate(`/requests/${order.id}`, { replace: true }) })
          }
        />
      </Card>
    </Page>
  )
}

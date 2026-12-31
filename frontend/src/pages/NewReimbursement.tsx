import { useMutation } from '@tanstack/react-query'
import { Link, useNavigate } from 'react-router'
import { createReimbursementMutation } from '../api/client'
import { rememberBudget } from '../finance/rememberedBudget'
import { ReimbursementForm } from '../finance/ReimbursementForm'
import { useShowUpdatedRequest } from '../finance/useShowUpdatedRequest'
import { BackButton } from '../ui/BackButton'
import { Card } from '../ui/Card'
import { PageHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'
import { textLinkClassName } from '../ui/sharedClassNames'
import { useAuth } from '../useAuth'

export function NewReimbursement() {
  const { state } = useAuth()
  const navigate = useNavigate()
  const showUpdatedRequest = useShowUpdatedRequest()

  const create = useMutation({
    ...createReimbursementMutation(),
    onSuccess: (request) => {
      rememberBudget(String(request.budget.id))
      showUpdatedRequest(request)
    },
  })

  if (state.status !== 'signed-in') return null

  return (
    <Page>
      <BackButton to="/requests" label="Back to FinOps" />
      <Card>
        <div>
          <PageHeading>New reimbursement</PageHeading>
          <p className="text-gray-500">
            Haven't bought it yet?{' '}
            <Link to="/requests/new/order" replace className={textLinkClassName}>
              Request an order
            </Link>
          </p>
        </div>
        {!state.user.profile && (
          <Notice>
            <a className={textLinkClassName} href={state.config.portalUrl}>
              Finish your portal profile
            </a>{' '}
            first: the voucher needs your full name and NUID.
          </Notice>
        )}
        <ReimbursementForm
          submitLabel="Submit reimbursement"
          isPending={create.isPending}
          error={create.error}
          onSubmit={(fields) =>
            create.mutate(
              { body: fields },
              {
                onSuccess: (request) => void navigate(`/requests/${request.id}`, { replace: true }),
              },
            )
          }
        />
      </Card>
    </Page>
  )
}

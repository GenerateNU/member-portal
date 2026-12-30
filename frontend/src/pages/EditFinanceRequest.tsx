import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Navigate, useLocation, useNavigate, useParams } from 'react-router'
import {
  editOrderMutation,
  editReimbursementMutation,
  errorMessage,
  getFinanceRequestOptions,
  getProductPreviewQueryKey,
  type FinanceRequestDetails,
} from '../api/client'
import { OrderForm } from '../finance/OrderForm'
import { ReimbursementForm } from '../finance/ReimbursementForm'
import { isAwaitingReview, showUpdatedRequest } from '../finance/requests'
import { SkeletonGroup, SkeletonLine } from '../Skeleton'
import { BackButton } from '../ui/BackButton'
import { Card } from '../ui/Card'
import { ErrorText } from '../ui/FormControls'
import { PageHeading } from '../ui/Heading'
import { Page } from '../ui/Page'
import { useAuth } from '../useAuth'

export function EditFinanceRequest() {
  const { state } = useAuth()
  const requestId = Number(useParams().requestId)
  const location = useLocation()
  const { data: request, error } = useQuery(getFinanceRequestOptions({ path: { requestId } }))
  if (state.status !== 'signed-in') return null

  const requestPath = `/requests/${requestId}`
  if (request && (request.requesterId !== state.user.id || !isAwaitingReview(request.status))) {
    return <Navigate to={requestPath} replace state={location.state} />
  }

  return (
    <Page>
      <BackButton to={requestPath} replace state={location.state} label="Back to request" />
      <Card>
        {request ? (
          <>
            <PageHeading>Edit {request.kind}</PageHeading>
            {request.kind === 'order' ? <EditOrder order={request} /> : <EditReimbursement reimbursement={request} />}
          </>
        ) : error ? (
          <ErrorText>{errorMessage(error)}</ErrorText>
        ) : (
          <SkeletonGroup label="Loading request">
            <SkeletonLine width="14rem" height="1.25rem" className="text-2xl" />
            <SkeletonLine width="10rem" height="0.875rem" />
          </SkeletonGroup>
        )}
      </Card>
    </Page>
  )
}

function useShowEditedRequest() {
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const location = useLocation()
  return (edited: FinanceRequestDetails) => {
    queryClient.removeQueries({ queryKey: getProductPreviewQueryKey({ path: { requestId: edited.id } }) })
    showUpdatedRequest(queryClient, edited)
    void navigate(`/requests/${edited.id}`, { replace: true, state: location.state })
  }
}

function EditOrder({ order }: { order: FinanceRequestDetails }) {
  const edit = useMutation({ ...editOrderMutation(), onSuccess: useShowEditedRequest() })
  return (
    <OrderForm
      order={order}
      submitLabel="Save changes"
      isPending={edit.isPending}
      error={edit.error}
      onSubmit={(body) => edit.mutate({ path: { requestId: order.id }, body })}
    />
  )
}

function EditReimbursement({ reimbursement }: { reimbursement: FinanceRequestDetails }) {
  const edit = useMutation({ ...editReimbursementMutation(), onSuccess: useShowEditedRequest() })
  return (
    <ReimbursementForm
      reimbursement={reimbursement}
      submitLabel="Save changes"
      isPending={edit.isPending}
      error={edit.error}
      onSubmit={(body) => edit.mutate({ path: { requestId: reimbursement.id }, body })}
    />
  )
}

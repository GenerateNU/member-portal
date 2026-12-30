import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useLocation, useParams } from 'react-router'
import {
  cancelFinanceRequestMutation,
  errorMessage,
  getFinanceRequestOptions,
  setFinanceRequestArchivedMutation,
  type FinanceRequestDetails as RequestDetails,
} from '../api/client'
import { canViewFinance, holdsModifier } from '../capabilities'
import { Receipts } from '../finance/Receipts'
import {
  formatCents,
  formatDateOnly,
  isAwaitingReview,
  isFinished,
  REQUEST_STATUS_LABELS,
  requestAmount,
  showUpdatedRequest,
} from '../finance/requests'
import { RequestStatusChip } from '../finance/RequestStatusChip'
import { ReviewForm } from '../finance/ReviewForm'
import { SkeletonGroup, SkeletonLine } from '../Skeleton'
import { BackButton } from '../ui/BackButton'
import { Button } from '../ui/Button'
import { buttonClassName } from '../ui/buttonClassName'
import { Card } from '../ui/Card'
import { Detail, DetailList } from '../ui/DetailList'
import { ErrorText } from '../ui/FormControls'
import { PageHeading, SectionHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'
import { textLinkClassName } from '../ui/sharedClassNames'
import { useAuth } from '../useAuth'

const EVENT_ACTION_LABELS: Record<string, string | undefined> = { archived: 'Archived', restored: 'Restored' }

export function FinanceRequestDetails() {
  const { state } = useAuth()
  const requestId = Number(useParams().requestId)
  const location = useLocation()
  const receiptError = (location.state as { receiptError?: string } | null)?.receiptError
  const query = useQuery(getFinanceRequestOptions({ path: { requestId } }))
  if (state.status !== 'signed-in') return null
  const me = state.user

  if (!query.data) {
    return (
      <Page>
        <BackButton to="/requests" label="Back to FinOps" />
        <Card>
          {query.isError ? (
            <ErrorText>{errorMessage(query.error)}</ErrorText>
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

  const request = query.data
  const isRequester = request.requesterId === me.id
  const canManageClaims = holdsModifier(me, 'finance_dashboard', 'manage_claims')
  const isArchived = request.archivedAt !== undefined
  const canReview = canManageClaims && request.status !== 'cancelled' && !isArchived

  return (
    <Page>
      {isRequester || !canViewFinance(me) ? (
        <BackButton to="/requests" label="Back to FinOps" />
      ) : (
        <BackButton to="/finance" label="Back to finance" />
      )}
      {receiptError && (
        <Notice className="whitespace-pre-line">
          Your request was saved, but not every receipt was. Add the missing ones below.{'\n'}
          {receiptError}
        </Notice>
      )}
      {request.archivedAt && <Notice>Archived {new Date(request.archivedAt).toLocaleDateString()}.</Notice>}
      <Card>
        <div className="flex items-start justify-between gap-4">
          <div className="min-w-0">
            <PageHeading>{request.number}</PageHeading>
            <p className="break-words">{request.description}</p>
          </div>
          <RequestStatusChip status={request.status} />
        </div>
        <RequestFacts request={request} />
        <div className="flex flex-wrap gap-2 empty:hidden">
          {request.kind === 'reimbursement' && canViewFinance(me) && (
            <Link to={`/requests/${request.id}/voucher`} className={buttonClassName({ variant: 'secondary' })}>
              Voucher
            </Link>
          )}
          {isRequester && isAwaitingReview(request.status) && <CancelButton requestId={request.id} />}
          {canManageClaims && isFinished(request.status) && (
            <ArchiveButton requestId={request.id} isArchived={isArchived} />
          )}
        </div>
      </Card>

      {request.kind === 'reimbursement' && (
        <Card>
          <SectionHeading>Receipts</SectionHeading>
          <Receipts request={request} isRequester={isRequester} />
        </Card>
      )}

      {canReview && (
        <Card>
          <SectionHeading>Review</SectionHeading>
          {isRequester ? (
            <p className="text-gray-500">This is your own request, so someone else in finance has to review it.</p>
          ) : (
            <ReviewForm key={request.events.length} request={request} />
          )}
        </Card>
      )}

      <Card>
        <SectionHeading>History</SectionHeading>
        <ol className="border-t border-gray-200">
          {request.events.toReversed().map((event) => (
            <li key={event.id} className="border-b border-gray-200 py-2.5">
              <p>
                <span className="font-semibold">
                  {EVENT_ACTION_LABELS[event.action] ?? REQUEST_STATUS_LABELS[event.status]}
                </span>
                {event.finalCents !== undefined && ` · final cost ${formatCents(event.finalCents)}`}
              </p>
              {event.note && <p className="whitespace-pre-line">{event.note}</p>}
              <p className="text-sm text-gray-500">
                {event.actorName && `${event.actorName}, `}
                {new Date(event.occurredAt).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' })}
              </p>
            </li>
          ))}
        </ol>
      </Card>
    </Page>
  )
}

function RequestFacts({ request }: { request: RequestDetails }) {
  return (
    <DetailList>
      <Detail term={request.finalCents === undefined ? 'Expected cost' : 'Final cost'}>
        {requestAmount(request)}
        {request.finalCents !== undefined && (
          <span className="text-gray-500"> (requested {formatCents(request.requestedCents)})</span>
        )}
      </Detail>
      {request.quantity !== undefined && request.unitCostCents !== undefined && (
        <Detail term="Quantity">
          {request.quantity} at {formatCents(request.unitCostCents)}
        </Detail>
      )}
      {request.productUrl && (
        <Detail term="Vendor">
          <a className={textLinkClassName} href={request.productUrl} target="_blank" rel="noreferrer">
            {request.vendor}
          </a>
        </Detail>
      )}
      <Detail term="Budget">
        {request.budget.team} · {request.budget.lineItem} ({request.budget.code})
      </Detail>
      <Detail term="Requester">
        {request.requesterName}
        {request.requesterEmail && request.requesterEmail !== request.requesterName && ` (${request.requesterEmail})`}
      </Detail>
      {request.purchasedOn && <Detail term="Purchased">{formatDateOnly(request.purchasedOn)}</Detail>}
      {request.preApproved && <Detail term="Pre-approved">Yes, according to the requester</Detail>}
      {request.voucher && <Detail term="Mail check to">{request.voucher.mailingAddress}</Detail>}
    </DetailList>
  )
}

function CancelButton({ requestId }: { requestId: number }) {
  const queryClient = useQueryClient()
  const cancel = useMutation({
    ...cancelFinanceRequestMutation(),
    onSuccess: (updated) => showUpdatedRequest(queryClient, updated),
  })
  return (
    <>
      <Button
        variant="secondary"
        busy={cancel.isPending}
        onClick={() => {
          if (window.confirm("Cancel this request? You can't undo this.")) cancel.mutate({ path: { requestId } })
        }}
      >
        Cancel request
      </Button>
      {cancel.error && <ErrorText>{errorMessage(cancel.error)}</ErrorText>}
    </>
  )
}

function ArchiveButton({ requestId, isArchived }: { requestId: number; isArchived: boolean }) {
  const queryClient = useQueryClient()
  const setArchived = useMutation({
    ...setFinanceRequestArchivedMutation(),
    onSuccess: (updated) => showUpdatedRequest(queryClient, updated),
  })
  return (
    <>
      <Button
        variant="secondary"
        busy={setArchived.isPending}
        onClick={() => setArchived.mutate({ path: { requestId }, body: { archived: !isArchived } })}
      >
        {isArchived ? 'Restore' : 'Archive'}
      </Button>
      {setArchived.error && <ErrorText>{errorMessage(setArchived.error)}</ErrorText>}
    </>
  )
}

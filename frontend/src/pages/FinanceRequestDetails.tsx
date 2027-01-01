import { useMutation, useQuery } from '@tanstack/react-query'
import { PencilIcon } from 'lucide-react'
import { useRef, useState } from 'react'
import { Link, useLocation, useParams } from 'react-router'
import {
  cancelFinanceRequestMutation,
  getFinanceRequestOptions,
  setFinanceRequestArchivedMutation,
  type FinanceRequestDetails as RequestDetails,
} from '../api/client'
import { canViewFinance, holdsModifier } from '../capabilities'
import { formatDate, formatDateTime } from '../dates'
import { CopyRequestLinkButton } from '../finance/CopyRequestLinkButton'
import { ProductPreview } from '../finance/ProductPreview'
import { Receipts } from '../finance/Receipts'
import {
  budgetLabel,
  formatCents,
  formatDateOnly,
  isAwaitingReview,
  isFinished,
  REQUEST_STATUS_LABELS,
  requestAmount,
} from '../finance/requests'
import { RequestReview } from '../finance/RequestReview'
import { RequestTracker } from '../finance/RequestTracker'
import { useShowUpdatedRequest } from '../finance/useShowUpdatedRequest'
import { SkeletonGroup, SkeletonLine } from '../Skeleton'
import { BackButton } from '../ui/BackButton'
import { Button } from '../ui/Button'
import { ErrorMessage } from '../ui/ErrorMessage'
import { buttonClassName } from '../ui/buttonClassName'
import { Card } from '../ui/Card'
import { closeModal } from '../ui/closeModal'
import { ConfirmModal } from '../ui/ConfirmModal'
import { Detail, DetailList } from '../ui/DetailList'
import { PageHeading, SectionHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'
import { iconButtonClassName, textLinkClassName } from '../ui/sharedClassNames'
import { useAuth } from '../useAuth'

type RequestEvent = RequestDetails['events'][number]

const EVENT_ACTION_LABELS: Record<Exclude<RequestEvent['action'], 'status'>, string> = {
  archived: 'Archived',
  restored: 'Restored',
  edited: 'Edited',
  receipt_added: 'Receipt added',
  receipt_removed: 'Receipt removed',
}

export function FinanceRequestDetails() {
  const { state } = useAuth()
  const requestId = useParams().requestId!
  const location = useLocation()
  const { receiptError, openedFromPath } = (location.state ?? {}) as { receiptError?: string; openedFromPath?: string }
  const query = useQuery(getFinanceRequestOptions({ path: { requestId } }))
  if (state.status !== 'signed-in') return null
  const me = state.user

  if (!query.data) {
    return (
      <Page>
        <BackButton to="/requests" label="Back to FinOps" />
        <Card>
          {query.isError ? (
            <ErrorMessage role="alert" error={query.error} />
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
  const canReview = canManageClaims && !isRequester && request.status !== 'cancelled' && !isArchived

  const listPath = openedFromPath ?? (isRequester || !canViewFinance(me) ? '/requests' : '/finance')

  return (
    <Page>
      <BackButton to={listPath} label={listPath.startsWith('/finance') ? 'Back to finance' : 'Back to FinOps'} />
      {receiptError && (
        <Notice className="whitespace-pre-line">
          Your request was saved, but not every receipt was. Add the missing ones below.{'\n'}
          {receiptError}
        </Notice>
      )}
      {request.archivedAt && <Notice>Archived {formatDate(request.archivedAt)}.</Notice>}
      <Card>
        <div className="flex items-start justify-between gap-4">
          <div className="min-w-0 break-words">
            <PageHeading>{request.description}</PageHeading>
          </div>
          <div className="flex shrink-0">
            {isRequester && isAwaitingReview(request.status) && (
              <Link
                to={`/requests/${request.id}/edit`}
                replace
                state={{ openedFromPath }}
                className={iconButtonClassName}
                aria-label="Edit request"
                title="Edit request"
              >
                <PencilIcon size={16} />
              </Link>
            )}
            <CopyRequestLinkButton requestId={request.id} />
          </div>
        </div>
        <RequestTracker request={request} />
        <RequestFacts request={request} />
        {request.productUrl && (
          <ProductPreview key={request.productUrl} requestId={request.id} productUrl={request.productUrl} />
        )}
        <div className="flex flex-wrap gap-2 empty:hidden">
          {request.kind === 'reimbursement' && canViewFinance(me) && (
            <Link
              to={`/requests/${request.id}/voucher`}
              state={{ openedFromPath }}
              className={buttonClassName({ variant: 'secondary' })}
            >
              Voucher
            </Link>
          )}
          {isRequester && isAwaitingReview(request.status) && <CancelButton requestId={request.id} />}
          {canManageClaims && isFinished(request.status) && (
            <ArchiveButton requestId={request.id} isArchived={isArchived} />
          )}
        </div>
      </Card>

      {canReview && (
        <Card>
          <RequestReview key={request.id} request={request} />
        </Card>
      )}

      {request.kind === 'reimbursement' && (
        <Card>
          <SectionHeading>Receipts</SectionHeading>
          <Receipts request={request} isRequester={isRequester} />
        </Card>
      )}

      <Card>
        <SectionHeading>History</SectionHeading>
        <ol>
          {request.events.toReversed().map((event) => (
            <li
              key={event.id}
              className="relative ml-1.5 border-l-2 border-gray-200 pb-5 pl-5 before:absolute before:top-1.5 before:-left-[0.4375rem] before:size-3 before:bg-gray-300 first:before:bg-ink last:border-transparent last:pb-0"
            >
              <p>
                <span className="font-semibold">
                  {event.action === 'status' ? REQUEST_STATUS_LABELS[event.status] : EVENT_ACTION_LABELS[event.action]}
                </span>
                {event.finalCents !== undefined && ` · final cost ${formatCents(event.finalCents)}`}
              </p>
              {event.note && <p className="whitespace-pre-line">{event.note}</p>}
              <p className="text-sm text-gray-500">
                {event.actorName && `${event.actorName}, `}
                {formatDateTime(event.occurredAt)}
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
      <Detail term="Budget">{budgetLabel(request.budget)}</Detail>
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

function CancelButton({ requestId }: { requestId: string }) {
  const showUpdatedRequest = useShowUpdatedRequest()
  const [confirming, setConfirming] = useState(false)
  const modal = useRef<HTMLDialogElement>(null)
  const cancel = useMutation({
    ...cancelFinanceRequestMutation(),
    onSuccess: async (request) => {
      // Showing the cancelled request removes this button and its modal, so let the modal fade out first.
      await closeModal(modal.current)
      showUpdatedRequest(request)
    },
  })
  return (
    <>
      <Button
        variant="secondary"
        aria-haspopup="dialog"
        onClick={() => {
          cancel.reset()
          setConfirming(true)
        }}
      >
        Cancel request
      </Button>
      {confirming && (
        <ConfirmModal
          ref={modal}
          title="Cancel this request?"
          confirmLabel="Cancel request"
          dismissLabel="Keep request"
          busy={cancel.isPending}
          error={cancel.error}
          onConfirm={() => cancel.mutate({ path: { requestId } })}
          onClose={() => setConfirming(false)}
        >
          You can’t undo this.
        </ConfirmModal>
      )}
    </>
  )
}

function ArchiveButton({ requestId, isArchived }: { requestId: string; isArchived: boolean }) {
  const showUpdatedRequest = useShowUpdatedRequest()
  const setArchived = useMutation({
    ...setFinanceRequestArchivedMutation(),
    onSuccess: showUpdatedRequest,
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
      <ErrorMessage role="alert" error={setArchived.error} />
    </>
  )
}

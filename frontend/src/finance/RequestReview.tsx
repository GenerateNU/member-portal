import { ArrowRightIcon } from 'lucide-react'
import { useRef, useState, type SubmitEvent } from 'react'
import { errorMessage, type FinanceRequestDetails } from '../api/client'
import { Button } from '../ui/Button'
import { ErrorText } from '../ui/FormControls'
import { SectionHeading } from '../ui/Heading'
import { ChangeStatusForm } from './ChangeStatusForm'
import { centsFromDollars, dollarsFromCents, REQUEST_STATUS_LABELS } from './requests'
import { reviewActions, type ReviewAction } from './reviewActions'
import { FinalCostField, RequesterNoteField } from './ReviewFields'
import { useSubmitReview } from './useSubmitReview'

export function RequestReview({ request }: { request: FinanceRequestDetails }) {
  const [isChangingStatus, setIsChangingStatus] = useState(false)
  const actions = reviewActions(request)
  const nextStatus = actions.find((action) => action.newStatus !== 'rejected')?.newStatus

  if (isChangingStatus) {
    return (
      <>
        <SectionHeading>Change status</SectionHeading>
        <ChangeStatusForm request={request} onCancel={() => setIsChangingStatus(false)} />
      </>
    )
  }

  return (
    <>
      <div className="flex items-start justify-between gap-4">
        <SectionHeading>
          <span className="flex flex-wrap items-center gap-x-2">
            {REQUEST_STATUS_LABELS[request.status]}
            {nextStatus && (
              <>
                <ArrowRightIcon size={20} aria-label="to" />
                <span className="text-blue">{REQUEST_STATUS_LABELS[nextStatus]}</span>
              </>
            )}
          </span>
        </SectionHeading>
        <Button variant="secondary" size="small" className="flex-none" onClick={() => setIsChangingStatus(true)}>
          Change status
        </Button>
      </div>
      {actions.length > 0 && <ReviewActionsForm request={request} actions={actions} />}
    </>
  )
}

function ReviewActionsForm({ request, actions }: { request: FinanceRequestDetails; actions: ReviewAction[] }) {
  const [finalCost, setFinalCost] = useState(dollarsFromCents(request.finalCents))
  const [note, setNote] = useState('')
  const noteRef = useRef<HTMLTextAreaElement>(null)
  const review = useSubmitReview(request)
  const canReject = actions.some((action) => action.newStatus === 'rejected')
  const canRecordFinalCost =
    request.kind === 'order' ? !canReject : actions.some((action) => action.newStatus !== 'rejected')

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    const clickedButton = e.nativeEvent.submitter as HTMLButtonElement | null
    const action = actions.find((a) => a.newStatus === clickedButton?.value)
    if (action) review.submit({ status: action.newStatus, finalCents: centsFromDollars(finalCost), note })
  }

  return (
    <form className="flex flex-col gap-4" onSubmit={submit}>
      {canRecordFinalCost && <FinalCostField request={request} value={finalCost} onChange={setFinalCost} />}
      <RequesterNoteField
        ref={noteRef}
        label={canReject ? 'Note to requester (required to reject)' : 'Note to requester (optional)'}
        value={note}
        onChange={setNote}
      />
      <div className="flex flex-wrap gap-2">
        {actions.map((action, index) => (
          <Button
            key={action.newStatus}
            type="submit"
            value={action.newStatus}
            variant={index === 0 && action.newStatus !== 'rejected' ? 'primary' : 'secondary'}
            busy={review.pendingStatus === action.newStatus}
            disabled={review.isPending}
            // Set before the browser validates the form, so only rejecting demands a note.
            onClick={() => {
              if (noteRef.current) noteRef.current.required = action.newStatus === 'rejected'
            }}
          >
            {action.label}
            {index === 0 && action.newStatus !== 'rejected' && <ArrowRightIcon size={18} />}
          </Button>
        ))}
      </div>
      {review.error && <ErrorText>{errorMessage(review.error)}</ErrorText>}
    </form>
  )
}

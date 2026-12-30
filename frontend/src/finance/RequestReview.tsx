import { ArrowRightIcon } from 'lucide-react'
import { useRef, useState, type SubmitEvent } from 'react'
import type { FinanceRequestDetails } from '../api/client'
import { Button } from '../ui/Button'
import { SectionHeading } from '../ui/Heading'
import { ChangeStatusForm } from './ChangeStatusForm'
import { centsFromDollars, dollarsFromCents, REQUEST_STATUS_LABELS } from './requests'
import { reviewActions, type ReviewAction } from './reviewActions'
import { FinalCostField, RequesterNoteField } from './ReviewFields'
import { ReviewProblem } from './ReviewProblem'
import { useSubmitReview, type SubmitReview } from './useSubmitReview'

export function RequestReview({ request }: { request: FinanceRequestDetails }) {
  const [isChangingStatus, setIsChangingStatus] = useState(false)
  const review = useSubmitReview(request)
  const actions = reviewActions(request)
  const nextStatus = actions.find((action) => action.newStatus !== 'rejected')?.newStatus

  function showChangeStatusForm(isShown: boolean) {
    review.clearError()
    setIsChangingStatus(isShown)
  }

  if (isChangingStatus) {
    return (
      <>
        <SectionHeading>Change status</SectionHeading>
        <ChangeStatusForm request={request} review={review} onClose={() => showChangeStatusForm(false)} />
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
        <Button variant="secondary" size="small" className="flex-none" onClick={() => showChangeStatusForm(true)}>
          Change status
        </Button>
      </div>
      {actions.length > 0 && <ReviewActionsForm request={request} review={review} actions={actions} />}
    </>
  )
}

function ReviewActionsForm({
  request,
  review,
  actions,
}: {
  request: FinanceRequestDetails
  review: SubmitReview
  actions: ReviewAction[]
}) {
  const [typedFinalCost, setTypedFinalCost] = useState<string>()
  const [note, setNote] = useState('')
  const noteRef = useRef<HTMLTextAreaElement>(null)
  const canReject = actions.some((action) => action.newStatus === 'rejected')
  const canRecordFinalCost =
    request.kind === 'order' ? !canReject : actions.some((action) => action.newStatus !== 'rejected')
  const savedFinalCost = dollarsFromCents(request.finalCents)
  const finalCost = canRecordFinalCost ? (typedFinalCost ?? savedFinalCost) : savedFinalCost

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    const clickedButton = e.nativeEvent.submitter as HTMLButtonElement | null
    const action = actions.find((a) => a.newStatus === clickedButton?.value)
    if (!action) return
    review.submit({ status: action.newStatus, finalCents: centsFromDollars(finalCost), note }, () => {
      setTypedFinalCost(undefined)
      setNote('')
    })
  }

  return (
    <form className="flex flex-col gap-4" onSubmit={submit}>
      {canRecordFinalCost && <FinalCostField request={request} value={finalCost} onChange={setTypedFinalCost} />}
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
            disabled={review.isPending || review.hasUncheckedChanges}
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
      <ReviewProblem review={review} />
    </form>
  )
}

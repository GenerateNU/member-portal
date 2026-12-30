import { useState, type FormEvent } from 'react'
import type { FinanceRequestDetails } from '../api/client'
import { Select } from '../Select'
import { Button } from '../ui/Button'
import { Field } from '../ui/FormControls'
import {
  centsFromDollars,
  dollarsFromCents,
  REQUEST_STATUS_LABELS,
  REVIEW_STATUSES,
  type RequestStatus,
} from './requests'
import { FinalCostField, RequesterNoteField } from './ReviewFields'
import { ReviewProblem } from './ReviewProblem'
import type { SubmitReview } from './useSubmitReview'

export function ChangeStatusForm({
  request,
  review,
  onClose,
}: {
  request: FinanceRequestDetails
  review: SubmitReview
  onClose: () => void
}) {
  const [chosenStatus, setChosenStatus] = useState<RequestStatus>()
  const [typedFinalCost, setTypedFinalCost] = useState<string>()
  const [note, setNote] = useState('')
  const status = chosenStatus ?? request.status
  const finalCost = typedFinalCost ?? dollarsFromCents(request.finalCents)

  function submit(e: FormEvent) {
    e.preventDefault()
    review.submit({ status, finalCents: centsFromDollars(finalCost), note }, onClose)
  }

  return (
    <form className="flex flex-col gap-4" onSubmit={submit}>
      <div className="flex flex-wrap gap-4">
        <Field label="Status">
          <Select
            label="Status"
            options={REVIEW_STATUSES[request.kind].map((s) => ({ value: s, label: REQUEST_STATUS_LABELS[s] }))}
            value={status}
            onChange={setChosenStatus}
          />
        </Field>
        <FinalCostField request={request} value={finalCost} onChange={setTypedFinalCost} />
      </div>
      <RequesterNoteField
        label={status === 'rejected' ? 'Note to requester' : 'Note to requester (optional)'}
        required={status === 'rejected'}
        value={note}
        onChange={setNote}
      />
      <div className="flex flex-wrap gap-2">
        <Button type="submit" busy={review.isPending} disabled={review.hasUncheckedChanges}>
          Save
        </Button>
        <Button variant="secondary" disabled={review.isPending} onClick={onClose}>
          Cancel
        </Button>
      </div>
      <ReviewProblem review={review} />
    </form>
  )
}

import { useState, type FormEvent } from 'react'
import { errorMessage, type FinanceRequestDetails } from '../api/client'
import { SingleSelect } from '../SingleSelect'
import { Button } from '../ui/Button'
import { ErrorText, Field } from '../ui/FormControls'
import {
  centsFromDollars,
  dollarsFromCents,
  REQUEST_STATUS_LABELS,
  REVIEW_STATUSES,
  type RequestStatus,
} from './requests'
import { FinalCostField, RequesterNoteField } from './ReviewFields'
import { useSubmitReview } from './useSubmitReview'

export function ChangeStatusForm({ request, onCancel }: { request: FinanceRequestDetails; onCancel: () => void }) {
  const [status, setStatus] = useState<RequestStatus>(request.status)
  const [finalCost, setFinalCost] = useState(dollarsFromCents(request.finalCents))
  const [note, setNote] = useState('')
  const review = useSubmitReview(request)

  function submit(e: FormEvent) {
    e.preventDefault()
    review.submit({ status, finalCents: centsFromDollars(finalCost), note })
  }

  return (
    <form className="flex flex-col gap-4" onSubmit={submit}>
      <div className="flex flex-wrap gap-4">
        <Field label="Status">
          <SingleSelect
            label="Status"
            options={REVIEW_STATUSES[request.kind].map((s) => ({ value: s, label: REQUEST_STATUS_LABELS[s] }))}
            value={status}
            onChange={setStatus}
          />
        </Field>
        <FinalCostField request={request} value={finalCost} onChange={setFinalCost} />
      </div>
      <RequesterNoteField
        label={status === 'rejected' ? 'Note to requester' : 'Note to requester (optional)'}
        required={status === 'rejected'}
        value={note}
        onChange={setNote}
      />
      <div className="flex flex-wrap gap-2">
        <Button type="submit" busy={review.isPending}>
          Save
        </Button>
        <Button variant="secondary" disabled={review.isPending} onClick={onCancel}>
          Cancel
        </Button>
      </div>
      {review.error && <ErrorText>{errorMessage(review.error)}</ErrorText>}
    </form>
  )
}

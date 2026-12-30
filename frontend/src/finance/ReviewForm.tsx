import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { errorMessage, reviewFinanceRequestMutation, type FinanceRequestDetails } from '../api/client'
import { SingleSelect } from '../SingleSelect'
import { Button } from '../ui/Button'
import { ErrorText, Field, Input, Textarea } from '../ui/FormControls'
import {
  centsFromDollars,
  dollarsFromCents,
  REQUEST_STATUS_LABELS,
  REVIEW_STATUSES,
  showUpdatedRequest,
  suggestedNextStatus,
  type RequestStatus,
} from './requests'

export function ReviewForm({ request }: { request: FinanceRequestDetails }) {
  const queryClient = useQueryClient()
  const [status, setStatus] = useState<RequestStatus>(suggestedNextStatus(request))
  const [finalCost, setFinalCost] = useState(dollarsFromCents(request.finalCents))
  const [note, setNote] = useState('')
  const review = useMutation({
    ...reviewFinanceRequestMutation(),
    onSuccess: (updated) => showUpdatedRequest(queryClient, updated),
  })

  function submit(e: FormEvent) {
    e.preventDefault()
    review.mutate({
      path: { requestId: request.id },
      body: {
        status,
        note: note.trim() || undefined,
        finalCents: centsFromDollars(finalCost),
        lastSeenEventId: request.events.at(-1)!.id,
      },
    })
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
        <Field label="Final cost" hint="With shipping and tax. Counts against the budget.">
          <Input
            type="number"
            min="0"
            step="0.01"
            inputMode="decimal"
            placeholder={dollarsFromCents(request.requestedCents)}
            value={finalCost}
            onChange={(e) => setFinalCost(e.target.value)}
          />
        </Field>
      </div>
      <Field label={status === 'rejected' ? 'Note' : 'Note (optional)'}>
        <Textarea
          rows={2}
          maxLength={1000}
          required={status === 'rejected'}
          value={note}
          onChange={(e) => setNote(e.target.value)}
        />
      </Field>
      <div>
        <Button type="submit" busy={review.isPending}>
          Save
        </Button>
      </div>
      {review.error && <ErrorText>{errorMessage(review.error)}</ErrorText>}
    </form>
  )
}

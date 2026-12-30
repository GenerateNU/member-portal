import { Button } from '../ui/Button'
import { ErrorMessage } from '../ui/ErrorMessage'
import { Notice } from '../ui/Notice'
import type { SubmitReview } from './useSubmitReview'

export function ReviewProblem({ review }: { review: SubmitReview }) {
  if (review.hasUncheckedChanges) {
    return (
      <div role="alert" className="flex flex-col items-start gap-2">
        <Notice className="w-full">
          This request changed since you opened it. Check its details, receipts, and history before you continue.
        </Notice>
        <Button variant="secondary" size="small" onClick={review.markChangesChecked}>
          I checked the changes
        </Button>
      </div>
    )
  }
  return <ErrorMessage role="alert" error={review.error} />
}

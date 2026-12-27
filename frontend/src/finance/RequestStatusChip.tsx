import { Chip } from '../ui/Chip'
import { REQUEST_STATUS_LABELS, type RequestStatus } from './requests'

const STATUSES_NEEDING_REQUESTER: RequestStatus[] = ['missing_receipt', 'arrived']

export function RequestStatusChip({ status }: { status: RequestStatus }) {
  return (
    <Chip tone={STATUSES_NEEDING_REQUESTER.includes(status) ? 'highlight' : 'plain'}>
      {REQUEST_STATUS_LABELS[status]}
    </Chip>
  )
}

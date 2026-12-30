import { Chip } from '../ui/Chip'
import { needsRequesterAction, REQUEST_STATUS_LABELS, type RequestStatus } from './requests'

export function RequestStatusChip({ status }: { status: RequestStatus }) {
  return <Chip tone={needsRequesterAction(status) ? 'highlight' : 'plain'}>{REQUEST_STATUS_LABELS[status]}</Chip>
}

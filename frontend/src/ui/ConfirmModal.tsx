import type { ComponentProps, ReactNode } from 'react'
import { Button } from './Button'
import { closeModal } from './closeModal'
import { ErrorMessage } from './ErrorMessage'
import { Modal } from './Modal'
import { dangerHoverClassName } from './sharedClassNames'

type Props = Pick<ComponentProps<typeof Modal>, 'ref' | 'title' | 'onClose'> & {
  children: ReactNode
  confirmLabel: string
  dismissLabel?: string
  busy: boolean
  error: unknown
  /** Close it with closeModal once this succeeds. It stays open to show an error. */
  onConfirm: () => void
}

/** Asks before doing something risky. */
export function ConfirmModal({
  ref,
  title,
  onClose,
  children,
  confirmLabel,
  dismissLabel = 'Cancel',
  busy,
  error,
  onConfirm,
}: Props) {
  return (
    <Modal ref={ref} title={title} onClose={onClose} locked={busy}>
      <div className="mt-4 flex flex-col gap-4">
        <p>{children}</p>
        <ErrorMessage role="alert" error={error} />
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="secondary" disabled={busy} onClick={() => void closeModal(ref.current)}>
            {dismissLabel}
          </Button>
          <Button className={dangerHoverClassName} busy={busy} onClick={onConfirm}>
            {confirmLabel}
          </Button>
        </div>
      </div>
    </Modal>
  )
}

import { CheckIcon, LinkIcon, XIcon } from 'lucide-react'
import { useEffect, useState } from 'react'
import { iconButtonClassName } from '../ui/sharedClassNames'

const COPY_FEEDBACK_MS = 2000

const COPY_LABELS = { idle: 'Copy link', copied: 'Copied', failed: "Couldn't copy" }

const COPY_ICONS = { idle: LinkIcon, copied: CheckIcon, failed: XIcon }

export function CopyRequestLinkButton({ requestId }: { requestId: number }) {
  const [copyStatus, setCopyStatus] = useState<keyof typeof COPY_LABELS>('idle')

  useEffect(() => {
    if (copyStatus === 'idle') return
    const timeout = window.setTimeout(() => setCopyStatus('idle'), COPY_FEEDBACK_MS)
    return () => window.clearTimeout(timeout)
  }, [copyStatus])

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(`${window.location.origin}/requests/${requestId}`)
      setCopyStatus('copied')
    } catch {
      setCopyStatus('failed')
    }
  }

  const CopyStatusIcon = COPY_ICONS[copyStatus]

  return (
    <button
      type="button"
      className={iconButtonClassName}
      aria-label="Copy link"
      title={COPY_LABELS[copyStatus]}
      onClick={copyLink}
    >
      <CopyStatusIcon size={16} />
      <span role="status" className="sr-only">
        {copyStatus !== 'idle' && COPY_LABELS[copyStatus]}
      </span>
    </button>
  )
}

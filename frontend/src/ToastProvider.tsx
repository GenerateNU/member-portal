import { CircleAlertIcon, CircleCheckIcon, InfoIcon, XIcon } from 'lucide-react'
import { useCallback, useEffect, useRef, useState, useSyncExternalStore, type ReactNode } from 'react'
import { twMerge } from 'tailwind-merge'
import { Notice } from './ui/Notice'
import { fadedOut } from './ui/closeModal'
import { ToastContext, type ToastTone } from './useToast'

const MAX_SHOWN_ON_MOBILE = 3
const MAX_SHOWN_ON_DESKTOP = 10
const SHOWN_FOR_MS = 5000

const TONES = {
  success: { Icon: CircleCheckIcon, className: 'border-l-green-600 bg-green-50', iconClassName: 'text-green-700' },
  error: { Icon: CircleAlertIcon, className: 'border-l-error bg-red-50', iconClassName: 'text-error' },
  info: { Icon: InfoIcon, className: 'border-l-blue bg-blue-50', iconClassName: 'text-blue' },
}

// The same width as Tailwind's md.
const desktop = window.matchMedia('(min-width: 48rem)')

function subscribeToDesktop(onChange: () => void) {
  desktop.addEventListener('change', onChange)
  return () => desktop.removeEventListener('change', onChange)
}

type QueuedToast = { id: number; message: string; tone: ToastTone }

/** Shows the oldest few toasts. The rest wait, and each appears once one ahead of it has gone. */
export function ToastProvider({ children }: { children: ReactNode }) {
  const [queue, setQueue] = useState<QueuedToast[]>([])
  const isDesktop = useSyncExternalStore(subscribeToDesktop, () => desktop.matches)
  const nextId = useRef(0)
  const showToast = useCallback((message: string, tone: ToastTone = 'success') => {
    const id = nextId.current++
    setQueue((q) => [...q, { id, message, tone }])
  }, [])
  const remove = useCallback((id: number) => setQueue((q) => q.filter((t) => t.id !== id)), [])

  return (
    <ToastContext value={showToast}>
      {children}
      {/* Always rendered, because screen readers only announce changes inside a region that was already there.
          Not atomic, so that a new toast doesn't make them read the others again. */}
      <div
        role="status"
        aria-atomic="false"
        className="pointer-events-none fixed inset-x-4 top-4 z-40 md:left-auto md:w-96 print:hidden"
      >
        {queue.slice(0, isDesktop ? MAX_SHOWN_ON_DESKTOP : MAX_SHOWN_ON_MOBILE).map((toast) => (
          <Toast key={toast.id} {...toast} onGone={remove} />
        ))}
      </div>
    </ToastContext>
  )
}

function Toast({ id, message, tone, onGone }: QueuedToast & { onGone: (id: number) => void }) {
  const ref = useRef<HTMLDivElement>(null)
  const [leaving, setLeaving] = useState(false)
  const { Icon, className, iconClassName } = TONES[tone]

  useEffect(() => {
    const timer = setTimeout(() => setLeaving(true), SHOWN_FOR_MS)
    return () => clearTimeout(timer)
  }, [])

  useEffect(() => {
    if (leaving) void fadedOut(ref.current).then(() => onGone(id))
  }, [leaving, id, onGone])

  return (
    <div
      ref={ref}
      data-leaving={leaving || undefined}
      // The row shrinks to nothing on the way out, so that the toasts below slide up.
      className="grid grid-rows-[1fr] transition-[opacity,translate,grid-template-rows] duration-300 ease-out data-leaving:-translate-y-4 data-leaving:grid-rows-[0fr] data-leaving:opacity-0 starting:-translate-y-4 starting:opacity-0 md:data-leaving:translate-x-8 md:data-leaving:translate-y-0 md:starting:translate-x-8 md:starting:translate-y-0"
    >
      <div className="min-h-0 overflow-hidden">
        <Notice className={twMerge('pointer-events-auto mb-2 flex items-center gap-3 py-2 pr-2', className)}>
          <Icon size={20} className={twMerge('flex-none', iconClassName)} />
          <span className="min-w-0 flex-1 wrap-anywhere">{message}</span>
          <button
            type="button"
            className="grid size-7 flex-none place-items-center hover:bg-ink/10"
            aria-label="Dismiss"
            onClick={() => setLeaving(true)}
          >
            <XIcon size={16} />
          </button>
        </Notice>
      </div>
    </div>
  )
}

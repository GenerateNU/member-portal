import { XIcon } from 'lucide-react'
import { useCallback, useEffect, useState, type ReactNode } from 'react'
import { ToastContext } from './useToast'

const SHOWN_FOR_MS = 8000

/** Shows one toast at a time: a new one replaces the last. */
export function ToastProvider({ children }: { children: ReactNode }) {
  const [toast, setToast] = useState<{ message: string } | null>(null)
  const showToast = useCallback((message: string) => setToast({ message }), [])

  useEffect(() => {
    if (!toast) return
    const timer = setTimeout(() => setToast(null), SHOWN_FOR_MS)
    return () => clearTimeout(timer)
  }, [toast])

  return (
    <ToastContext value={showToast}>
      {children}
      {/* Always rendered, because screen readers only announce changes inside a region that was already there. */}
      <div role="status" className="pointer-events-none fixed inset-x-4 bottom-4 z-40 flex justify-center">
        {toast && (
          <div className="pointer-events-auto flex max-w-md items-center gap-3 border border-ink bg-white py-2 pr-2 pl-4 shadow-[4px_4px_0_var(--color-ink)]">
            <span>{toast.message}</span>
            <button
              type="button"
              className="grid size-8 flex-none place-items-center hover:bg-gray-100"
              aria-label="Dismiss"
              onClick={() => setToast(null)}
            >
              <XIcon size={16} />
            </button>
          </div>
        )}
      </div>
    </ToastContext>
  )
}

import { createContext, use } from 'react'

export type ToastTone = 'success' | 'error' | 'info'

export const ToastContext = createContext<((message: string, tone?: ToastTone) => void) | null>(null)

/** Returns a function that shows a short message, as a success unless told otherwise. It stays up when the page changes. */
export function useToast() {
  const showToast = use(ToastContext)
  if (!showToast) throw new Error('useToast must be used inside <ToastProvider>')
  return showToast
}

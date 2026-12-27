import { createContext, use } from 'react'

export const ToastContext = createContext<((message: string) => void) | null>(null)

/** Returns a function that shows a short message, which stays up when the page changes. */
export function useToast() {
  const showToast = use(ToastContext)
  if (!showToast) throw new Error('useToast must be used inside <ToastProvider>')
  return showToast
}

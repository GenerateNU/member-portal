import type { ComponentProps } from 'react'
import { errorMessage } from '../api/client'

/** Describes a failed request, followed by any children. Renders nothing when there is no error. */
export function ErrorMessage({
  error,
  fallback,
  children,
  ...props
}: Omit<ComponentProps<'p'>, 'className'> & { error: unknown; fallback?: string }) {
  if (!error) return null
  return (
    <p className="text-sm text-error" {...props}>
      {errorMessage(error, fallback)}
      {children}
    </p>
  )
}

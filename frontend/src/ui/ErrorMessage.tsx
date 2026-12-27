import type { ComponentProps } from 'react'
import { describeError } from '../api/client'

/** Describes a failed request, followed by any children. Renders nothing when there is no error. */
export function ErrorMessage({
  error,
  fallback,
  children,
  ...props
}: Omit<ComponentProps<'div'>, 'className'> & { error: unknown; fallback?: string }) {
  if (!error) return null
  const { summary, details } = describeError(error, fallback)
  return (
    <div className="text-sm text-error" {...props}>
      {summary}
      {details.length > 0 && (
        <>
          :
          <ul className="mt-1 list-disc pl-5">
            {details.map((detail, i) => (
              <li key={i}>{detail}</li>
            ))}
          </ul>
        </>
      )}
      {children}
    </div>
  )
}

import type { ComponentProps } from 'react'
import { twMerge } from 'tailwind-merge'

export function Notice({ className, ...props }: ComponentProps<'p'>) {
  return (
    <p
      className={twMerge(
        'border border-l-4 border-ink border-l-yellow bg-yellow-soft px-3 py-2.5 text-sm',
        className,
      )}
      {...props}
    />
  )
}

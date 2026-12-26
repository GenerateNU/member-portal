import type { ComponentProps } from 'react'
import { twMerge } from 'tailwind-merge'

export function MutedText({ small, className, ...props }: ComponentProps<'p'> & { small?: boolean }) {
  return <p className={twMerge('text-gray-500', small && 'text-sm', className)} {...props} />
}

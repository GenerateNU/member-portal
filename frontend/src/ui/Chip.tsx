import type { ComponentProps } from 'react'
import { twMerge } from 'tailwind-merge'

type ChipTone = 'plain' | 'highlight'

export function Chip({ tone = 'plain', className, ...props }: ComponentProps<'span'> & { tone?: ChipTone }) {
  return (
    <span
      className={twMerge(
        'inline-block cursor-default border border-ink px-2 py-[0.3125rem] font-mono text-xs leading-none font-bold whitespace-nowrap',
        tone === 'highlight' ? 'bg-yellow' : 'bg-white',
        className,
      )}
      {...props}
    />
  )
}

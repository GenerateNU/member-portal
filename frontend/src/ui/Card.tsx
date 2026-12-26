import type { ComponentProps } from 'react'
import { twMerge } from 'tailwind-merge'

export function Card({ className, ...props }: ComponentProps<'section'>) {
  return (
    <section className={twMerge('flex w-full flex-col gap-4 border border-ink bg-white p-6', className)} {...props} />
  )
}

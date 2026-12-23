import type { ComponentProps } from 'react'
import { twMerge } from 'tailwind-merge'

export function Page({ className, ...props }: ComponentProps<'main'>) {
  return <main className={twMerge('mx-auto flex max-w-page flex-col gap-4 p-6', className)} {...props} />
}

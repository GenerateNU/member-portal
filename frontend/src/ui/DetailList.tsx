import type { ComponentProps, ReactNode } from 'react'
import { twMerge } from 'tailwind-merge'

export function DetailList({ className, ...props }: ComponentProps<'dl'>) {
  return <dl className={twMerge('mt-3 grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1', className)} {...props} />
}

export function Detail({ term, children }: { term: ReactNode; children: ReactNode }) {
  return (
    <>
      <dt className="text-gray-500">{term}</dt>
      <dd>{children}</dd>
    </>
  )
}

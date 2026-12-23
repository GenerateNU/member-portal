import type { ComponentProps } from 'react'
import { twMerge } from 'tailwind-merge'

const formControlBoxClassName = 'border border-line-strong bg-white px-3 py-2 text-ink'

export const formControlClassName = `${formControlBoxClassName} focus:border-blue focus:outline-2 focus:-outline-offset-1 focus:outline-blue`

export const formControlButtonClassName = `${formControlBoxClassName} focus-visible:border-blue focus-visible:-outline-offset-1`

export function Input({ className, ...props }: ComponentProps<'input'>) {
  return <input className={twMerge(formControlClassName, className)} {...props} />
}

export function Select({ className, ...props }: ComponentProps<'select'>) {
  return <select className={twMerge(formControlClassName, className)} {...props} />
}

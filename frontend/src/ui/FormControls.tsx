import type { ComponentProps, ReactNode } from 'react'
import { twMerge } from 'tailwind-merge'

const formControlBoxClassName = 'border border-gray-300 bg-white px-3 py-2 text-ink'

export const formControlClassName = `${formControlBoxClassName} focus:border-blue focus:outline-2 focus:-outline-offset-1 focus:outline-blue`

export const formControlButtonClassName = `${formControlBoxClassName} focus-visible:border-blue focus-visible:-outline-offset-1`

export function Input({ className, ...props }: ComponentProps<'input'>) {
  return <input className={twMerge(formControlClassName, className)} {...props} />
}

export function Select({ className, ...props }: ComponentProps<'select'>) {
  return <select className={twMerge(formControlClassName, className)} {...props} />
}

export function Textarea({ className, ...props }: ComponentProps<'textarea'>) {
  return <textarea className={twMerge(formControlClassName, className)} {...props} />
}

export function Field({ label, hint, children }: { label: string; hint?: ReactNode; children: ReactNode }) {
  return (
    <label className="flex min-w-0 flex-1 flex-col gap-1">
      <span className="font-semibold">{label}</span>
      {children}
      {hint && <span className="text-sm text-gray-500">{hint}</span>}
    </label>
  )
}

export function ErrorText({ children }: { children: ReactNode }) {
  return (
    <p className="text-sm text-red-700" role="alert">
      {children}
    </p>
  )
}

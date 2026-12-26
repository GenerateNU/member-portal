import type { ComponentProps } from 'react'
import { twMerge } from 'tailwind-merge'
import { Spinner } from '../Skeleton'
import { buttonClassName, type ButtonSize, type ButtonVariant } from './buttonClassName'

type ButtonProps = ComponentProps<'button'> & {
  variant?: ButtonVariant
  size?: ButtonSize
  busy?: boolean
}

export function Button({ variant, size, busy, disabled, type = 'button', className, children, ...props }: ButtonProps) {
  return (
    <button
      type={type}
      aria-busy={busy || undefined}
      disabled={disabled || busy}
      className={twMerge(
        buttonClassName({ variant, size }),
        busy && 'relative cursor-progress opacity-100!',
        className,
      )}
      {...props}
    >
      <span className={busy ? 'invisible contents' : 'contents'}>{children}</span>
      {busy && <Spinner className="absolute inset-0 m-auto" />}
    </button>
  )
}

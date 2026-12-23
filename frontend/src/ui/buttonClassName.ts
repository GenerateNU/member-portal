import { twMerge } from 'tailwind-merge'

export type ButtonVariant = 'primary' | 'secondary' | 'link'
export type ButtonSize = 'small' | 'medium' | 'large'

const filledButtonBase =
  'inline-flex items-center justify-center gap-2 border border-ink font-mono font-bold leading-normal no-underline transition-colors duration-120 disabled:cursor-default disabled:opacity-50 not-disabled:hover:border-blue not-disabled:hover:bg-blue not-disabled:hover:text-white'

const variantClassNames: Record<ButtonVariant, string> = {
  primary: `${filledButtonBase} bg-ink text-white`,
  secondary: `${filledButtonBase} bg-white text-ink`,
  link: 'font-sans font-medium text-muted underline not-disabled:hover:text-blue',
}

const sizeClassNames: Record<ButtonSize, string> = {
  small: 'px-2.5 py-1 text-[0.8125rem]',
  medium: 'px-4 py-2 text-[0.9375rem]',
  large: 'justify-between px-5 py-3.5 text-base',
}

export function buttonClassName({
  variant = 'primary',
  size = 'medium',
}: { variant?: ButtonVariant; size?: ButtonSize } = {}) {
  return variant === 'link' ? variantClassNames.link : twMerge(variantClassNames[variant], sizeClassNames[size])
}

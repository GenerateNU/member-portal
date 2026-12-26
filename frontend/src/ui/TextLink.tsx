import type { ComponentProps } from 'react'
import { twMerge } from 'tailwind-merge'
import { textLinkClassName } from './sharedClassNames'

/** A link to another site. For pages in this app, use a router Link with textLinkClassName. */
export function TextLink({ className, ...props }: ComponentProps<'a'>) {
  return <a className={twMerge(textLinkClassName, className)} {...props} />
}

import type { ComponentProps } from 'react'

export function ErrorText(props: ComponentProps<'p'>) {
  return <p className="text-sm text-red-700" {...props} />
}

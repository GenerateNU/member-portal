import type { ComponentProps } from 'react'

export function PageHeading(props: ComponentProps<'h1'>) {
  return <h1 className="mb-1 font-mono text-2xl leading-tight font-bold tracking-tight" {...props} />
}

export function SectionHeading(props: ComponentProps<'h2'>) {
  return <h2 className="mb-1 font-mono text-lg leading-tight font-bold tracking-tight" {...props} />
}

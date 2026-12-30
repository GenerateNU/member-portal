import { twMerge } from 'tailwind-merge'
import { OutlinedLogo } from './OutlinedLogo'

export function Brand({
  size = 32,
  outlined = false,
  nameClassName,
}: {
  size?: number
  outlined?: boolean
  nameClassName?: string
}) {
  return (
    <span className="inline-flex items-center gap-2.5">
      {outlined ? (
        <OutlinedLogo size={size} strokeWidth={2.5} />
      ) : (
        <img className="block" src="/generate-logo.svg" alt="" width={size} height={size} />
      )}
      <span className={twMerge('font-mono text-lg leading-[1.1] font-bold tracking-tight', nameClassName)}>
        Member Portal
      </span>
    </span>
  )
}

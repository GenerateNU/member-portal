import { twMerge } from 'tailwind-merge'

export function Brand({
  size = 32,
  logoClassName,
  nameClassName,
}: {
  size?: number
  logoClassName?: string
  nameClassName?: string
}) {
  return (
    <span className="inline-flex items-center gap-2.5">
      <img className={twMerge('block', logoClassName)} src="/generate-logo.svg" alt="" width={size} height={size} />
      <span className={twMerge('font-mono text-lg leading-[1.1] font-bold tracking-tight', nameClassName)}>
        Member Portal
      </span>
    </span>
  )
}

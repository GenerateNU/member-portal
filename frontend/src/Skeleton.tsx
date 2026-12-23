import type { CSSProperties, ReactNode } from 'react'
import { twMerge } from 'tailwind-merge'

export function Skeleton({
  width = '100%',
  height = '1em',
  circle,
  style,
}: {
  width?: CSSProperties['width']
  height?: CSSProperties['height']
  circle?: boolean
  style?: CSSProperties
}) {
  return (
    <span
      className={twMerge(
        'block max-w-full flex-none animate-shimmer bg-linear-to-r from-skeleton from-25% via-skeleton-shine via-50% to-skeleton to-75% bg-size-[200%_100%] motion-reduce:[animation-duration:2.8s]',
        circle && 'rounded-full',
      )}
      style={{ width, height, ...style }}
      aria-hidden="true"
    />
  )
}

export function SkeletonLine({
  width,
  height,
  className,
}: {
  width?: CSSProperties['width']
  height?: CSSProperties['height']
  className?: string
}) {
  return (
    <span className={twMerge('flex h-[1.5em] items-center', className)}>
      <Skeleton width={width} height={height} />
    </span>
  )
}

export function Spinner({ size = 16, className }: { size?: number; className?: string }) {
  return (
    <span
      className={twMerge(
        'inline-block flex-none animate-spin rounded-full border-2 border-current border-r-transparent motion-reduce:[animation-duration:2.8s]',
        className,
      )}
      style={{ width: size, height: size }}
      aria-hidden="true"
    />
  )
}

export function SkeletonGroup({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="animate-fade-in-delayed motion-reduce:animate-none" role="status" aria-label={label} aria-busy="true">
      {children}
    </div>
  )
}

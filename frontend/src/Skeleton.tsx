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
        'block max-w-full flex-none animate-pulse bg-gray-200 motion-reduce:animate-none',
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
    <span className={twMerge('flex h-lh items-center', className)}>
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
    <div
      className="transition-opacity delay-150 duration-200 starting:opacity-0"
      role="status"
      aria-label={label}
      aria-busy="true"
    >
      {children}
    </div>
  )
}

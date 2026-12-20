import type { CSSProperties, ReactNode } from 'react'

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
  return <span className="skeleton" data-circle={circle || undefined} style={{ width, height, ...style }} aria-hidden="true" />
}

export function Spinner({ size = 16 }: { size?: number }) {
  return <span className="spinner" style={{ width: size, height: size }} aria-hidden="true" />
}

export function SkeletonGroup({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="skeleton-group" role="status" aria-label={label} aria-busy="true">
      {children}
    </div>
  )
}

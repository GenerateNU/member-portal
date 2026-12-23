import { useState } from 'react'

const avatarClassName =
  'grid flex-none place-items-center rounded-full border border-ink bg-yellow object-cover font-mono leading-none font-bold'

export function Avatar({ name, src, size = 40 }: { name: string; src?: string; size?: number }) {
  const [failed, setFailed] = useState(false)
  const [loaded, setLoaded] = useState(false)
  const style = { width: size, height: size, fontSize: size * 0.35 }

  const initials = (
    <span className={avatarClassName} style={style} aria-hidden="true">
      {name
        .split(/[\s@.]+/)
        .filter(Boolean)
        .slice(0, 2)
        .map((part) => part[0]!.toUpperCase())
        .join('') || '?'}
    </span>
  )
  if (!src || failed) return initials

  return (
    <span className="relative inline-block flex-none" style={{ width: size, height: size }}>
      {!loaded && initials}
      <img
        className={`${avatarClassName} absolute inset-0 transition-opacity duration-200 data-loading:opacity-0`}
        src={src}
        alt=""
        style={style}
        data-loading={!loaded || undefined}
        // Already cached: show it at once instead of fading.
        ref={(img) => {
          if (img?.complete && img.naturalWidth > 0) setLoaded(true)
        }}
        onLoad={() => setLoaded(true)}
        onError={() => setFailed(true)}
      />
    </span>
  )
}

import { useState } from 'react'

export function Avatar({ name, src, size = 40 }: { name: string; src?: string; size?: number }) {
  const [failed, setFailed] = useState(false)
  const [loaded, setLoaded] = useState(false)
  const style = { width: size, height: size, fontSize: size * 0.35 }

  const initials = (
    <span className="avatar" style={style} aria-hidden="true">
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
    <span className="avatar-stack" style={{ width: size, height: size }}>
      {!loaded && initials}
      <img
        className="avatar"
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

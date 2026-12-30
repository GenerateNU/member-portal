const RING_PATH = 'M24.04 12.28A27 27 0 1 1 -17.74 -20.36L-11.31 -12.7A17 17 0 1 0 15.05 7.9Z'
const SPOKE_PATH = 'M-9.41 -30.58A32 32 0 0 1 9.41 -30.58L4.78 -16.32A17 17 0 0 0 -4.78 -16.32Z'
const SPOKES = [
  { angle: -10, delay: '0s' },
  { angle: 38, delay: '0.2s' },
  { angle: 86, delay: '0.4s' },
]

export function OutlinedLogo({
  size,
  strokeWidth = 1,
  animated = false,
}: {
  size: number
  strokeWidth?: number
  animated?: boolean
}) {
  return (
    <svg
      className="block fill-none stroke-current"
      viewBox="-42 -42 84 84"
      width={size}
      height={size}
      strokeWidth={strokeWidth}
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d={RING_PATH} />
      {SPOKES.map(({ angle, delay }) => (
        <g key={angle} transform={`rotate(${angle})`}>
          <path
            className={animated ? 'animate-fire-spoke motion-reduce:animate-none' : undefined}
            style={{ animationDelay: delay }}
            d={SPOKE_PATH}
          />
        </g>
      ))}
      <circle r={10} />
    </svg>
  )
}

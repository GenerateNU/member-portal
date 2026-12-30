const CIRCUIT_LINES = [
  {
    name: 'purple-to-red',
    path: 'M345 -40V150H45V375H270',
    startY: 0,
    endY: 400,
    startColor: '#a855f0',
    endColor: '#ff6666',
  },
  {
    name: 'yellow-to-green',
    path: 'M420 60V225H120V300H345V450H120V525',
    startY: 300,
    endY: 550,
    startColor: '#ffbf3c',
    endColor: '#8fcb80',
  },
  {
    name: 'green-to-blue',
    path: 'M420 300V525H195V600H520',
    startY: 275,
    endY: 600,
    startColor: '#70d093',
    endColor: '#187dff',
  },
]

export function GradientCircuitLines({ className }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 465 625"
      preserveAspectRatio="xMaxYMin meet"
      overflow="visible"
      fill="none"
      strokeWidth={50}
      strokeLinecap="round"
      aria-hidden="true"
    >
      {CIRCUIT_LINES.map(({ name, path, startY, endY, startColor, endColor }) => (
        <g key={name}>
          <linearGradient id={name} gradientUnits="userSpaceOnUse" x1={0} x2={0} y1={startY} y2={endY}>
            <stop stopColor={startColor} />
            <stop offset={1} stopColor={endColor} />
          </linearGradient>
          <path d={path} stroke={`url(#${name})`} />
        </g>
      ))}
    </svg>
  )
}

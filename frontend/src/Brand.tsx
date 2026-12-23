export function Brand({ size = 32 }: { size?: number }) {
  return (
    <span className="brand">
      <img src="/generate-logo.svg" alt="" width={size} height={size} />
      <span className="brand-name">Member Portal</span>
    </span>
  )
}

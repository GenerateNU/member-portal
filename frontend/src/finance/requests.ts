const dollarFormat = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' })

export function formatCents(cents: number) {
  return dollarFormat.format(cents / 100)
}

export function centsFromDollars(dollars: string): number | null {
  const amount = Number(dollars)
  return dollars.trim() && Number.isFinite(amount) && amount >= 0 ? Math.round(amount * 100) : null
}

export function dollarsFromCents(cents: number | null | undefined) {
  return cents == null ? '' : (cents / 100).toFixed(2)
}

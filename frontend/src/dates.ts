export function formatDate(timestamp: string) {
  return new Date(timestamp).toLocaleDateString()
}

export function formatDateTime(timestamp: string) {
  return new Date(timestamp).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
}

/** The local day of a timestamp, as the value of an <input type="date">. */
export function dateInputValue(timestamp: string) {
  const d = new Date(timestamp)
  const twoDigits = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${twoDigits(d.getMonth() + 1)}-${twoDigits(d.getDate())}`
}

export function startOfLocalDay(dateInput: string) {
  const [year, month, day] = dateInput.split('-').map(Number)
  return new Date(year!, month! - 1, day).toISOString()
}

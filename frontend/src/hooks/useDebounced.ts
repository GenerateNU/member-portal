import { useEffect, useState } from 'react'

/** The value once it has stopped changing for delayMs. Clearing it takes effect at once. */
export function useDebounced(value: string, delayMs: number): string {
  const [debouncedValue, setDebouncedValue] = useState(value)
  const isCleared = value === ''

  useEffect(() => {
    const timeoutId = setTimeout(() => setDebouncedValue(value), isCleared ? 0 : delayMs)
    return () => clearTimeout(timeoutId)
  }, [value, isCleared, delayMs])

  return isCleared ? '' : debouncedValue
}

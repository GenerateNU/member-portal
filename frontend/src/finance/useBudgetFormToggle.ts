import { useRef, useState } from 'react'
import { flushSync } from 'react-dom'

/** Counts openings so that each one can start a new form, while a closed form stays rendered as it collapses. */
export function useBudgetFormToggle() {
  const [isOpen, setIsOpen] = useState(false)
  const [timesOpened, setTimesOpened] = useState(0)
  const openButtonRef = useRef<HTMLButtonElement>(null)

  function open() {
    setIsOpen(true)
    setTimesOpened((times) => times + 1)
  }

  function close() {
    // The button can only take focus once it is visible again.
    flushSync(() => setIsOpen(false))
    openButtonRef.current?.focus({ preventScroll: true })
  }

  return { isOpen, timesOpened, openButtonRef, open, close }
}

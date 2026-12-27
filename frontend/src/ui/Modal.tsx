import { useId, useLayoutEffect, useRef, type ReactNode } from 'react'
import { SectionHeading } from './Heading'

type Props = {
  title: string
  children: ReactNode
  /** Called when the browser closes it, for example on Escape. */
  onClose: () => void
  /** Keeps Escape from closing it, for example while saving. */
  locked?: boolean
}

/** Open for as long as it is rendered. The browser traps focus inside, then returns it to where it was. */
export function Modal({ title, children, onClose, locked }: Props) {
  const ref = useRef<HTMLDialogElement>(null)
  const titleId = useId()

  // A layout effect, because focus only returns if the dialog closes before it leaves the page.
  useLayoutEffect(() => {
    const dialog = ref.current
    dialog?.showModal()
    return () => dialog?.close()
  }, [])

  return (
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      // Overflow stays visible so that an open Select can extend past the edge.
      className="m-auto w-[calc(100%-2rem)] max-w-md overflow-visible border border-ink bg-white p-6 text-ink backdrop:bg-ink/50"
      onCancel={(e) => {
        if (locked) e.preventDefault()
      }}
      onClose={(e) => {
        // StrictMode closes and reopens it at once in development, and that close event arrives after it is open again.
        if (!e.currentTarget.open) onClose()
      }}
    >
      <SectionHeading id={titleId}>{title}</SectionHeading>
      {children}
    </dialog>
  )
}

import { useId, useLayoutEffect, type ReactNode, type RefObject } from 'react'
import { fadedOut } from './closeModal'
import { SectionHeading } from './Heading'

type Props = {
  /** Pass it to closeModal to close the modal with a fade, instead of just no longer rendering it. */
  ref: RefObject<HTMLDialogElement | null>
  title: string
  children: ReactNode
  /** Called once it has closed and faded out, by closeModal or Escape. Stop rendering it here. */
  onClose: () => void
  /** Keeps Escape from closing it, for example while saving. */
  locked?: boolean
}

// Display and overlay change only once the fade ends, so that it stays visible, and on top, while fading out.
const fadeClassName =
  'opacity-0 transition-[opacity,display,overlay] transition-discrete duration-200 open:opacity-100 starting:open:opacity-0 backdrop:opacity-0 backdrop:transition-[opacity,display,overlay] backdrop:transition-discrete backdrop:duration-200 open:backdrop:opacity-100 starting:open:backdrop:opacity-0'

/** Open for as long as it is rendered. The browser traps focus inside, then returns it to where it was. */
export function Modal({ ref, title, children, onClose, locked }: Props) {
  const titleId = useId()

  // A layout effect, because focus only returns if the dialog closes before it leaves the page.
  useLayoutEffect(() => {
    const dialog = ref.current
    dialog?.showModal()
    return () => dialog?.close()
  }, [ref])

  return (
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      // Overflow stays visible so that an open Select can extend past the edge.
      className={`m-auto w-[calc(100%-2rem)] max-w-md overflow-visible border border-ink bg-white p-6 text-ink backdrop:bg-ink/50 ${fadeClassName}`}
      onCancel={(e) => {
        if (locked) e.preventDefault()
      }}
      onClose={(e) => {
        // StrictMode closes and reopens it at once in development, and that close event arrives after it is open again.
        if (!e.currentTarget.open) void fadedOut(e.currentTarget).then(onClose)
      }}
    >
      <SectionHeading id={titleId}>{title}</SectionHeading>
      {children}
    </dialog>
  )
}

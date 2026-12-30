import { ChevronUpIcon } from 'lucide-react'
import { useEffect, useId, useRef, useState, type ReactNode } from 'react'
import { twMerge } from 'tailwind-merge'
import { Spinner } from './Skeleton'
import { formControlButtonClassName } from './ui/FormControls'

export function SelectDropdown({
  label,
  selectedLabel,
  placeholder,
  disabled,
  pending,
  className,
  panelClassName,
  closeOnChoose,
  children,
}: {
  label: string
  selectedLabel: string
  placeholder: string
  disabled?: boolean
  pending?: boolean
  className?: string
  panelClassName?: string
  closeOnChoose?: boolean
  children: ReactNode
}) {
  const [open, setOpen] = useState(false)
  const rootRef = useRef<HTMLDivElement>(null)
  const buttonRef = useRef<HTMLButtonElement>(null)
  const panelId = useId()

  function close() {
    setOpen(false)
    buttonRef.current?.focus()
  }

  useEffect(() => {
    if (!open) return
    function onPointerDown(e: PointerEvent) {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false)
    }
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === 'Escape') close()
    }
    document.addEventListener('pointerdown', onPointerDown)
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('pointerdown', onPointerDown)
      document.removeEventListener('keydown', onKeyDown)
    }
  }, [open])

  return (
    <div
      className={twMerge('relative min-w-0', className)}
      ref={rootRef}
      aria-busy={pending || undefined}
      onBlur={(e) => {
        if (e.relatedTarget && !e.currentTarget.contains(e.relatedTarget)) setOpen(false)
      }}
    >
      <button
        ref={buttonRef}
        type="button"
        className={twMerge(
          formControlButtonClassName,
          'group/select flex w-full items-center justify-between gap-2 text-left disabled:opacity-50 not-disabled:hover:border-ink',
        )}
        aria-label={`${label}: ${selectedLabel || placeholder}`}
        aria-expanded={open}
        aria-controls={panelId}
        disabled={disabled}
        onClick={() => setOpen((o) => !o)}
      >
        <span className={twMerge('truncate', !selectedLabel && 'text-gray-500')}>{selectedLabel || placeholder}</span>
        {pending ? (
          <Spinner />
        ) : (
          <ChevronUpIcon
            size={16}
            className="flex-none rotate-180 transition-[rotate] duration-150 group-aria-expanded/select:rotate-0"
          />
        )}
      </button>
      {open && (
        <div
          className={twMerge(
            'absolute inset-x-0 top-[calc(100%+0.25rem)] z-10 min-w-64 border border-ink bg-white p-1.5 shadow-[4px_4px_0_var(--color-ink)]',
            panelClassName,
          )}
          id={panelId}
          onClick={(e) => {
            if (closeOnChoose && (e.target as Element).closest('[role=option]')) close()
          }}
        >
          {children}
        </div>
      )}
    </div>
  )
}

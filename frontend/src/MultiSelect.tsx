import { useEffect, useId, useRef, useState } from 'react'
import { twMerge } from 'tailwind-merge'
import { ChevronIcon } from './icons'
import { Spinner } from './Skeleton'
import { formControlButtonClassName } from './ui/FormControls'

export type Option<T extends string> = {
  value: T
  label: string
  description?: string
  disabled?: boolean
}

type Props<T extends string> = {
  options: Option<T>[]
  value: T[]
  onChange: (value: T[]) => void
  label: string
  placeholder?: string
  disabled?: boolean
  pending?: boolean
  className?: string
}

export function MultiSelect<T extends string>({
  options,
  value,
  onChange,
  label,
  placeholder = 'None',
  disabled,
  pending,
  className,
}: Props<T>) {
  const [open, setOpen] = useState(false)
  const rootRef = useRef<HTMLDivElement>(null)
  const buttonRef = useRef<HTMLButtonElement>(null)
  const panelId = useId()

  useEffect(() => {
    if (!open) return
    function onPointerDown(e: PointerEvent) {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false)
    }
    function onKeyDown(e: KeyboardEvent) {
      if (e.key !== 'Escape') return
      setOpen(false)
      buttonRef.current?.focus()
    }
    document.addEventListener('pointerdown', onPointerDown)
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('pointerdown', onPointerDown)
      document.removeEventListener('keydown', onKeyDown)
    }
  }, [open])

  const selected = options.filter((o) => value.includes(o.value))

  function toggle(v: T) {
    const next = value.includes(v) ? value.filter((x) => x !== v) : [...value, v]
    onChange(options.map((o) => o.value).filter((x) => next.includes(x)))
  }

  return (
    <div className={twMerge('relative min-w-0', className)} ref={rootRef} aria-busy={pending || undefined}>
      <button
        ref={buttonRef}
        type="button"
        className={twMerge(
          formControlButtonClassName,
          'group/select flex w-full items-center justify-between gap-2 text-left disabled:opacity-50 not-disabled:hover:border-ink',
        )}
        aria-label={`${label}: ${selected.map((o) => o.label).join(', ') || placeholder}`}
        aria-expanded={open}
        aria-controls={panelId}
        disabled={disabled}
        onClick={() => setOpen((o) => !o)}
      >
        <span className={twMerge('truncate', !selected.length && 'text-gray-500')}>
          {selected.map((o) => o.label).join(', ') || placeholder}
        </span>
        {pending ? (
          <Spinner />
        ) : (
          <ChevronIcon className="flex-none rotate-180 transition-[rotate] duration-150 group-aria-expanded/select:rotate-0" />
        )}
      </button>
      {open && (
        <fieldset
          className="absolute inset-x-0 top-[calc(100%+0.25rem)] z-10 flex min-w-64 flex-col border border-ink bg-white p-1.5 shadow-[4px_4px_0_var(--color-ink)]"
          id={panelId}
        >
          <legend className="sr-only">{label}</legend>
          {options.map((o) => (
            <label
              key={o.value}
              className="flex cursor-pointer items-start gap-2.5 p-2 text-[0.9375rem] hover:bg-gray-100 data-disabled:cursor-default data-disabled:opacity-60"
              data-disabled={o.disabled || undefined}
            >
              <input
                className="mt-1 accent-blue"
                type="checkbox"
                checked={value.includes(o.value)}
                disabled={o.disabled || pending}
                onChange={() => toggle(o.value)}
              />
              <span>
                {o.label}
                {o.description && <span className="text-sm text-gray-500"> — {o.description}</span>}
              </span>
            </label>
          ))}
        </fieldset>
      )}
    </div>
  )
}

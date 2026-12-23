import { useEffect, useId, useRef, useState } from 'react'
import { ChevronIcon } from './icons'
import { Spinner } from './Skeleton'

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
}

export function MultiSelect<T extends string>({
  options,
  value,
  onChange,
  label,
  placeholder = 'None',
  disabled,
  pending,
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
    <div className="multi-select" ref={rootRef} aria-busy={pending || undefined}>
      <button
        ref={buttonRef}
        type="button"
        className="select-button"
        aria-label={`${label}: ${selected.map((o) => o.label).join(', ') || placeholder}`}
        aria-expanded={open}
        aria-controls={panelId}
        disabled={disabled}
        onClick={() => setOpen((o) => !o)}
      >
        <span className={selected.length ? undefined : 'muted'}>
          {selected.map((o) => o.label).join(', ') || placeholder}
        </span>
        {pending ? <Spinner /> : <ChevronIcon />}
      </button>
      {open && (
        <fieldset className="multi-select-panel" id={panelId}>
          <legend className="sr-only">{label}</legend>
          {options.map((o) => (
            <label key={o.value} className="multi-select-option" data-disabled={o.disabled || undefined}>
              <input
                type="checkbox"
                checked={value.includes(o.value)}
                disabled={o.disabled || pending}
                onChange={() => toggle(o.value)}
              />
              <span>
                {o.label}
                {o.description && <span className="muted small"> — {o.description}</span>}
              </span>
            </label>
          ))}
        </fieldset>
      )}
    </div>
  )
}

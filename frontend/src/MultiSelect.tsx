import { useId } from 'react'
import { twMerge } from 'tailwind-merge'
import { usePopover } from './hooks/usePopover'
import { SelectTrigger, selectPanelClassName } from './ui/SelectTrigger'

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
  const { open, setOpen, rootRef, triggerRef } = usePopover()
  const panelId = useId()

  const selected = options.filter((o) => value.includes(o.value))

  function toggle(v: T) {
    const next = value.includes(v) ? value.filter((x) => x !== v) : [...value, v]
    onChange(options.map((o) => o.value).filter((x) => next.includes(x)))
  }

  return (
    <div className={twMerge('relative min-w-0', className)} ref={rootRef} aria-busy={pending || undefined}>
      <SelectTrigger
        ref={triggerRef}
        aria-label={`${label}: ${selected.map((o) => o.label).join(', ') || placeholder}`}
        aria-expanded={open}
        aria-controls={panelId}
        disabled={disabled}
        pending={pending}
        muted={!selected.length}
        onClick={() => setOpen((o) => !o)}
      >
        {selected.map((o) => o.label).join(', ') || placeholder}
      </SelectTrigger>
      {open && (
        <fieldset className={twMerge(selectPanelClassName, 'min-w-64')} id={panelId}>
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

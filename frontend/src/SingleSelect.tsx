import { useEffect, useRef, type KeyboardEvent } from 'react'
import { SelectDropdown } from './SelectDropdown'

export type SingleSelectOption<T extends string> = {
  value: T
  label: string
  group?: string
}

type Props<T extends string> = {
  options: SingleSelectOption<T>[]
  value: T
  onChange: (value: T) => void
  label: string
  placeholder?: string
  required?: boolean
  className?: string
}

export function SingleSelect<T extends string>({
  options,
  value,
  onChange,
  label,
  placeholder = 'None',
  required,
  className,
}: Props<T>) {
  return (
    <div className={className}>
      <div className="relative">
        <SelectDropdown
          label={label}
          selectedLabel={options.find((o) => o.value === value)?.label ?? ''}
          placeholder={placeholder}
          closeOnChoose
          panelClassName="right-auto max-h-80 w-max max-w-80 min-w-full overflow-y-auto"
        >
          <OptionList options={options} value={value} label={label} onChoose={onChange} />
        </SelectDropdown>
        {required && (
          <input
            className="pointer-events-none absolute inset-x-0 bottom-0 h-px opacity-0"
            aria-label={label}
            tabIndex={-1}
            autoComplete="off"
            required
            value={value}
            onChange={() => {}}
          />
        )}
      </div>
    </div>
  )
}

function OptionList<T extends string>({
  options,
  value,
  label,
  onChoose,
}: {
  options: SingleSelectOption<T>[]
  value: T
  label: string
  onChoose: (value: T) => void
}) {
  const listRef = useRef<HTMLDivElement>(null)
  const groups = [...new Set(options.map((o) => o.group))]

  useEffect(() => {
    const list = listRef.current
    const initial = list?.querySelector<HTMLElement>('[aria-selected=true]') ?? list?.querySelector('button')
    initial?.focus()
  }, [])

  function moveFocus(e: KeyboardEvent<HTMLDivElement>) {
    const buttons = [...e.currentTarget.querySelectorAll('button')]
    const current = buttons.indexOf(document.activeElement as HTMLButtonElement)
    const destinations: Record<string, number> = {
      ArrowDown: Math.min(current + 1, buttons.length - 1),
      ArrowUp: Math.max(current - 1, 0),
      Home: 0,
      End: buttons.length - 1,
    }
    const destination = destinations[e.key]
    if (destination === undefined) return
    e.preventDefault()
    buttons[destination]?.focus()
  }

  return (
    <div ref={listRef} role="listbox" aria-label={label} onKeyDown={moveFocus} onClick={(e) => e.preventDefault()}>
      {groups.map((group) => (
        <div key={group ?? ''} role={group ? 'group' : 'presentation'} aria-label={group}>
          {group && <p className="px-2 pt-2 pb-1 text-sm font-semibold text-gray-500">{group}</p>}
          {options
            .filter((o) => o.group === group)
            .map((o) => (
              <button
                key={o.value}
                type="button"
                role="option"
                aria-selected={o.value === value}
                tabIndex={-1}
                className="block w-full cursor-pointer p-2 text-left text-[0.9375rem] hover:bg-gray-100 focus-visible:-outline-offset-2 aria-selected:font-semibold"
                onClick={() => onChoose(o.value)}
              >
                {o.label}
              </button>
            ))}
        </div>
      ))}
    </div>
  )
}

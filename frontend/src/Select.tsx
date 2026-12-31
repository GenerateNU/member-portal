import { CheckIcon } from 'lucide-react'
import { useEffect, useId, useRef, useState, type KeyboardEvent, type ReactNode } from 'react'
import { twMerge } from 'tailwind-merge'
import { usePopover } from './hooks/usePopover'
import type { Option } from './MultiSelect'
import { SelectTrigger, selectPanelClassName } from './ui/SelectTrigger'

export type SelectOption<T extends string> = Pick<Option<T>, 'value' | 'label'> & { icon?: ReactNode; group?: string }

type Props<T extends string> = {
  options: SelectOption<T>[]
  value: T
  onChange: (value: T) => void
  label: string
  placeholder?: string
  required?: boolean
  disabled?: boolean
  pending?: boolean
  autoFocus?: boolean
  className?: string
}

const TYPEAHEAD_RESET_MS = 500

/** Focus stays on the trigger; arrow keys and typing move the highlight, and only Enter, Space or a click chooses. */
export function Select<T extends string>({
  options: ungroupedOptions,
  value,
  onChange,
  label,
  placeholder,
  required,
  disabled,
  pending,
  autoFocus,
  className,
}: Props<T>) {
  const { open, setOpen, rootRef, triggerRef } = usePopover()
  const [activeIndex, setActiveIndex] = useState(0)
  const activeRef = useRef<HTMLLIElement>(null)
  const typed = useRef({ text: '', at: 0 })
  const listId = useId()
  const optionId = (i: number) => `${listId}-${i}`

  const groups = [...new Set(ungroupedOptions.map((o) => o.group))]
  const options = groups.flatMap((group) => ungroupedOptions.filter((o) => o.group === group))
  const selectedIndex = options.findIndex((o) => o.value === value)

  useEffect(() => {
    if (open) activeRef.current?.scrollIntoView({ block: 'nearest' })
  }, [open, activeIndex])

  function show() {
    if (pending) return
    setActiveIndex(Math.max(selectedIndex, 0))
    setOpen(true)
  }

  function choose(i: number) {
    setOpen(false)
    const chosen = options[i]
    if (chosen && chosen.value !== value) onChange(chosen.value)
  }

  function typeahead(key: string, at: number) {
    const continuing = at - typed.current.at < TYPEAHEAD_RESET_MS
    const text = (continuing ? typed.current.text : '') + key.toLowerCase()
    typed.current = { text, at }
    const match = options.findIndex((o) => o.label.toLowerCase().startsWith(text))
    if (match >= 0) setActiveIndex(match)
  }

  function onKeyDown(e: KeyboardEvent) {
    if (e.ctrlKey || e.metaKey || e.altKey) return
    if (e.key === 'Tab') {
      setOpen(false)
      return
    }
    const last = options.length - 1
    const isTyping = e.timeStamp - typed.current.at < TYPEAHEAD_RESET_MS
    const isCharacter = e.key.length === 1 && (e.key !== ' ' || isTyping)

    if (isCharacter) {
      if (!open) show()
      typeahead(e.key, e.timeStamp)
    } else if (!open) {
      if (!['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(e.key)) return
      show()
    } else if (e.key === 'ArrowDown') setActiveIndex((i) => Math.min(i + 1, last))
    else if (e.key === 'ArrowUp') setActiveIndex((i) => Math.max(i - 1, 0))
    else if (e.key === 'Home') setActiveIndex(0)
    else if (e.key === 'End') setActiveIndex(last)
    else if (e.key === 'Enter' || e.key === ' ') choose(activeIndex)
    else return
    e.preventDefault()
  }

  function optionsInGroup(group: string | undefined) {
    return options.map(
      (o, i) =>
        o.group === group && (
          <li
            key={o.value}
            id={optionId(i)}
            ref={i === activeIndex ? activeRef : undefined}
            role="option"
            aria-selected={i === selectedIndex}
            className="flex cursor-pointer items-center justify-between gap-2.5 p-2 text-[0.9375rem] data-active:bg-gray-100"
            data-active={i === activeIndex || undefined}
            onPointerMove={() => setActiveIndex(i)}
            onClick={() => choose(i)}
          >
            <span>
              {o.icon}
              {o.label}
            </span>
            {i === selectedIndex && <CheckIcon size={16} className="flex-none text-blue" />}
          </li>
        ),
    )
  }

  return (
    <div className={twMerge('relative min-w-0', className)} ref={rootRef} aria-busy={pending || undefined}>
      <SelectTrigger
        ref={triggerRef}
        role="combobox"
        aria-label={label}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={listId}
        aria-activedescendant={open ? optionId(activeIndex) : undefined}
        autoFocus={autoFocus}
        disabled={disabled}
        pending={pending}
        muted={selectedIndex === -1}
        onKeyDown={onKeyDown}
        onClick={(e) => {
          // Safari doesn't focus a clicked button, and the keyboard handling needs focus here.
          e.currentTarget.focus()
          if (open) setOpen(false)
          else show()
        }}
      >
        {options[selectedIndex]?.icon}
        {options[selectedIndex]?.label ?? placeholder}
      </SelectTrigger>
      {required && (
        <input
          className="pointer-events-none absolute inset-x-0 bottom-0 h-px opacity-0"
          aria-label={label}
          tabIndex={-1}
          autoComplete="off"
          required
          value={value}
          onChange={() => {}}
          onFocus={() => triggerRef.current?.focus()}
        />
      )}
      {open && (
        <ul
          id={listId}
          role="listbox"
          aria-label={label}
          className={twMerge(selectPanelClassName, 'max-h-72 overflow-y-auto')}
          onMouseDown={(e) => e.preventDefault()}
          // A surrounding label would otherwise pass the click on to the trigger, which reopens the list.
          onClick={(e) => e.preventDefault()}
        >
          {groups.map((group) =>
            group ? (
              <li key={group} role="group" aria-label={group}>
                <p className="px-2 pt-2 pb-1 text-sm font-semibold text-gray-500">{group}</p>
                <ul role="presentation">{optionsInGroup(group)}</ul>
              </li>
            ) : (
              optionsInGroup(group)
            ),
          )}
        </ul>
      )}
    </div>
  )
}

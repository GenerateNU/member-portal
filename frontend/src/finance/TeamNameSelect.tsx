import { useQuery } from '@tanstack/react-query'
import { CheckIcon, ChevronUpIcon } from 'lucide-react'
import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react'
import { twMerge } from 'tailwind-merge'
import { listTeamsOptions } from '../api/client'
import { Spinner } from '../Skeleton'
import { Input } from '../ui/FormControls'
import { selectPanelClassName } from '../ui/SelectTrigger'

const ALL_TEAMS = { value: '', label: 'All teams' }

type Props = { branchId: string; value: string; onChange: (teamName: string) => void }

export function TeamNameSelect({ branchId, value, onChange }: Props) {
  const teams = useQuery(listTeamsOptions())
  const [open, setOpen] = useState(false)
  const [searchText, setSearchText] = useState<string | null>(null)
  const [activeIndex, setActiveIndex] = useState(0)
  const activeRef = useRef<HTMLLIElement>(null)
  const listId = useId()
  const optionId = (index: number) => `${listId}-${index}`

  const branchTeamNames = teams.data?.filter((t) => t.branch === branchId).map((t) => t.name) ?? []
  const teamNames = [...new Set(value ? [...branchTeamNames, value] : branchTeamNames)].sort((a, b) =>
    a.localeCompare(b),
  )
  const typedName = searchText?.trim() ?? ''
  const lowerCaseTypedName = typedName.toLowerCase()
  const startsWithTypedName = (label: string) => label.toLowerCase().startsWith(lowerCaseTypedName)
  const exactTeamName = teamNames.find((name) => name.toLowerCase() === lowerCaseTypedName)
  const options = [ALL_TEAMS, ...teamNames.map((name) => ({ value: name, label: name }))]
    .filter((o) => o.label.toLowerCase().includes(lowerCaseTypedName))
    .sort((a, b) => Number(startsWithTypedName(b.label)) - Number(startsWithTypedName(a.label)))

  useEffect(() => {
    if (open) activeRef.current?.scrollIntoView({ block: 'nearest' })
  }, [open, activeIndex])

  function show() {
    if (open) return
    setActiveIndex(teamNames.indexOf(value) + 1)
    setOpen(true)
  }

  function close() {
    setOpen(false)
    setSearchText(null)
  }

  function choose(teamName: string) {
    onChange(teamName)
    close()
  }

  function onBlur() {
    if (searchText !== null && !typedName) choose(ALL_TEAMS.value)
    else if (exactTeamName) choose(exactTeamName)
    else close()
  }

  function onKeyDown(e: KeyboardEvent) {
    if (e.nativeEvent.isComposing) return
    if (!open) {
      if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return
      show()
    } else if (e.key === 'ArrowDown') setActiveIndex(Math.max(Math.min(activeIndex + 1, options.length - 1), 0))
    else if (e.key === 'ArrowUp') setActiveIndex(Math.max(activeIndex - 1, 0))
    else if (e.key === 'Enter') activeRef.current?.click()
    else if (e.key === 'Escape') close()
    else return
    e.preventDefault()
  }

  return (
    <div className="relative min-w-0">
      <Input
        className="w-full pr-9 disabled:opacity-50"
        role="combobox"
        aria-label="Team"
        aria-expanded={open}
        aria-controls={listId}
        aria-autocomplete="list"
        aria-activedescendant={open && options.length > 0 ? optionId(activeIndex) : undefined}
        placeholder={ALL_TEAMS.label}
        maxLength={100}
        autoComplete="off"
        spellCheck={false}
        disabled={!branchId}
        value={searchText ?? value}
        onFocus={(e) => e.target.select()}
        onClick={show}
        onChange={(e) => {
          setSearchText(e.target.value)
          setActiveIndex(0)
          setOpen(true)
        }}
        onKeyDown={onKeyDown}
        onBlur={onBlur}
      />
      <span className="pointer-events-none absolute top-1/2 right-3 -translate-y-1/2">
        {teams.isLoading ? (
          <Spinner />
        ) : (
          <ChevronUpIcon
            size={16}
            className={twMerge('transition-[rotate] duration-150', !open && 'rotate-180', !branchId && 'opacity-50')}
          />
        )}
      </span>
      {open && (
        <ul
          id={listId}
          role="listbox"
          aria-label="Team"
          className={twMerge(
            selectPanelClassName,
            'max-h-72 overflow-y-auto transition-[opacity,translate] duration-150 starting:-translate-y-1 starting:opacity-0',
          )}
          onMouseDown={(e) => e.preventDefault()}
          // The surrounding label would otherwise pass the click on to the input, which reopens the list.
          onClick={(e) => e.preventDefault()}
        >
          {options.length === 0 && (
            <li role="presentation" className="p-2 text-[0.9375rem] text-gray-500">
              No teams found
            </li>
          )}
          {options.map((option, index) => (
            <li
              key={option.label}
              id={optionId(index)}
              ref={index === activeIndex ? activeRef : undefined}
              role="option"
              aria-selected={option.value === value}
              data-active={index === activeIndex || undefined}
              className="flex cursor-pointer items-center justify-between gap-2.5 p-2 text-[0.9375rem] data-active:bg-gray-100"
              onPointerMove={() => setActiveIndex(index)}
              onClick={() => choose(option.value)}
            >
              <span className="min-w-0 wrap-break-word">{option.label}</span>
              {option.value === value && <CheckIcon size={16} className="flex-none text-blue" />}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

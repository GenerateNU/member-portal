import { SearchIcon, XIcon } from 'lucide-react'
import { useRef } from 'react'
import { twMerge } from 'tailwind-merge'
import { Spinner } from '../Skeleton'
import { Input } from './FormControls'

const inputEndClassName = 'absolute top-1/2 right-1.5 grid size-7 -translate-y-1/2 place-items-center text-gray-500'

/** A search box with a button to clear it, which a spinner replaces while `searching`. Escape clears it too. */
export function SearchInput({
  className,
  label,
  placeholder,
  value,
  onChange,
  searching,
  maxLength = 100,
}: {
  className?: string
  label: string
  placeholder: string
  value: string
  onChange: (value: string) => void
  searching: boolean
  maxLength?: number
}) {
  const input = useRef<HTMLInputElement>(null)

  return (
    <div className={twMerge('relative', className)}>
      <SearchIcon className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-gray-500" />
      <Input
        className="w-full px-10 [&::-webkit-search-cancel-button]:appearance-none"
        ref={input}
        type="search"
        aria-label={label}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === 'Escape' && value) {
            e.preventDefault()
            onChange('')
          }
        }}
        placeholder={placeholder}
        maxLength={maxLength}
        autoComplete="off"
        spellCheck={false}
      />
      {searching ? (
        <span className={inputEndClassName} role="status" aria-label="Searching">
          <Spinner />
        </span>
      ) : (
        value && (
          <button
            type="button"
            className={`${inputEndClassName} hover:bg-gray-100 hover:text-ink focus-visible:outline-offset-0`}
            aria-label="Clear search"
            title="Clear search"
            onClick={() => {
              onChange('')
              input.current?.focus()
            }}
          >
            <XIcon size={16} />
          </button>
        )
      )}
    </div>
  )
}

import { ChevronUpIcon } from 'lucide-react'
import type { ComponentProps } from 'react'
import { twMerge } from 'tailwind-merge'
import { Spinner } from '../Skeleton'
import { formControlButtonClassName } from './FormControls'

export const selectPanelClassName =
  'absolute inset-x-0 top-[calc(100%+0.25rem)] z-10 flex flex-col border border-ink bg-white p-1.5 shadow-[4px_4px_0_var(--color-ink)]'

type Props = Omit<ComponentProps<'button'>, 'type' | 'className'> & { muted?: boolean; pending?: boolean }

/** The closed state of Select and MultiSelect: the current value and a chevron that follows aria-expanded. */
export function SelectTrigger({ muted, pending, children, ...props }: Props) {
  return (
    <button
      type="button"
      className={twMerge(
        formControlButtonClassName,
        'group/select flex w-full items-center justify-between gap-2 text-left disabled:opacity-50 not-disabled:hover:border-ink',
      )}
      {...props}
    >
      <span className={twMerge('truncate', muted && 'text-gray-500')}>{children}</span>
      {pending ? (
        <Spinner />
      ) : (
        <ChevronUpIcon
          size={16}
          className="flex-none rotate-180 transition-[rotate] duration-150 group-aria-expanded/select:rotate-0"
        />
      )}
    </button>
  )
}

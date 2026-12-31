import { ChevronUpIcon } from 'lucide-react'
import { useId } from 'react'
import { twMerge } from 'tailwind-merge'
import type { Budget } from '../api/client'
import { BranchSquare } from '../BranchLabel'
import { useBranches } from '../branches'
import { Collapsible } from '../ui/Collapsible'
import { SectionHeading } from '../ui/Heading'
import type { SavedBudget } from './BudgetForm'
import { BudgetItem } from './BudgetItem'

export function BranchBudgets({
  branchId,
  branchName,
  budgets,
  open,
  onToggle,
  canEdit,
  savedBudgetId,
  onSaved,
  onSavedHighlightEnd,
}: {
  branchId: string | null
  branchName: string
  budgets: Budget[]
  open: boolean
  onToggle: () => void
  canEdit: boolean
  savedBudgetId: string | null
  onSaved: (saved: SavedBudget) => void
  onSavedHighlightEnd: () => void
}) {
  const contentId = useId()
  const color = useBranches().data?.find((b) => b.id === branchId)?.color
  return (
    <section>
      <SectionHeading>
        <button
          type="button"
          className="group/branch flex w-full items-center gap-3 px-2 py-2.5 text-left transition-colors duration-120 hover:bg-gray-100"
          aria-expanded={open}
          aria-controls={contentId}
          onClick={onToggle}
        >
          <ChevronUpIcon
            size={18}
            className="flex-none rotate-90 transition-[rotate] duration-200 group-aria-expanded/branch:rotate-180"
          />
          <span className="min-w-0 grow">
            {color && <BranchSquare color={color} />}
            {branchName}
          </span>
          <span className="font-sans text-sm font-normal tracking-normal text-gray-500">
            {budgets.length} {budgets.length === 1 ? 'budget' : 'budgets'}
          </span>
        </button>
      </SectionHeading>
      <Collapsible id={contentId} open={open}>
        <ul className="border-t border-gray-200">
          {budgets.map((b) => (
            <li
              key={b.id}
              className={twMerge(
                'border-b border-gray-200 px-2 py-3',
                b.id === savedBudgetId && 'animate-saved-highlight motion-reduce:animate-none',
              )}
              onAnimationEnd={(e) => {
                if (e.target === e.currentTarget) onSavedHighlightEnd()
              }}
            >
              <BudgetItem budget={b} canEdit={canEdit} onSaved={onSaved} />
            </li>
          ))}
        </ul>
      </Collapsible>
    </section>
  )
}

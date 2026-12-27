import type { ComponentProps } from 'react'
import type { BudgetName } from '../api/client'
import { Select } from '../ui/FormControls'

export function BudgetSelect({ budgets, ...props }: ComponentProps<'select'> & { budgets: BudgetName[] }) {
  const branches = [...new Set(budgets.map((b) => b.branch))]
  return (
    <Select required {...props}>
      <option value="">Choose a budget</option>
      {branches.map((branch) => (
        <optgroup key={branch} label={branch}>
          {budgets
            .filter((b) => b.branch === branch)
            .map((b) => (
              <option key={b.id} value={b.id}>
                {b.team} · {b.lineItem} ({b.code})
              </option>
            ))}
        </optgroup>
      ))}
    </Select>
  )
}

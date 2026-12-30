import type { BudgetName } from '../api/client'
import { Select } from '../Select'
import { budgetLabel } from './requests'

export function BudgetSelect({
  budgets,
  value,
  onChange,
}: {
  budgets: BudgetName[]
  value: string
  onChange: (budgetId: string) => void
}) {
  return (
    <Select
      label="Budget"
      placeholder="Choose a budget"
      required
      options={budgets.map((b) => ({
        value: String(b.id),
        label: budgetLabel(b),
        group: b.branch,
      }))}
      value={value}
      onChange={onChange}
    />
  )
}

import type { BudgetName } from '../api/client'
import { SingleSelect } from '../SingleSelect'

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
    <SingleSelect
      label="Budget"
      placeholder="Choose a budget"
      required
      options={budgets.map((b) => ({
        value: String(b.id),
        label: `${b.team} · ${b.lineItem} (${b.code})`,
        group: b.branch,
      }))}
      value={value}
      onChange={onChange}
    />
  )
}

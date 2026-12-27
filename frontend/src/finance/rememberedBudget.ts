import type { BudgetName } from '../api/client'

const LAST_BUDGET_KEY = 'last-budget-id'

export function rememberBudget(budgetId: string) {
  localStorage.setItem(LAST_BUDGET_KEY, budgetId)
}

export function rememberedBudget(budgets: BudgetName[]) {
  const id = localStorage.getItem(LAST_BUDGET_KEY)
  return budgets.some((b) => String(b.id) === id) ? id! : ''
}

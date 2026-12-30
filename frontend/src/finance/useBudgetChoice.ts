import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { getNewRequestFormOptions, type BudgetName } from '../api/client'
import { rememberedBudget } from './rememberedBudget'

export function useBudgetChoice(currentBudget?: BudgetName) {
  const chargeableBudgets = useQuery(getNewRequestFormOptions()).data?.budgets ?? []
  const [chosenBudgetId, setBudgetId] = useState(currentBudget && String(currentBudget.id))
  const budgets =
    currentBudget && !chargeableBudgets.some((b) => b.id === currentBudget.id)
      ? [currentBudget, ...chargeableBudgets]
      : chargeableBudgets
  return { budgets, budgetId: chosenBudgetId ?? rememberedBudget(budgets), setBudgetId }
}

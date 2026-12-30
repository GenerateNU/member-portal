import { useQuery } from '@tanstack/react-query'
import { useState, type FormEvent, type ReactNode } from 'react'
import {
  errorMessage,
  getNewRequestFormOptions,
  type ErrorModel,
  type FinanceRequestDetails,
  type ReimbursementFieldsWritable,
} from '../api/client'
import { Button } from '../ui/Button'
import { ErrorText, Field, Input, Textarea } from '../ui/FormControls'
import { BudgetSelect } from './BudgetSelect'
import { centsFromDollars, dollarsFromCents } from './requests'
import { useBudgetChoice } from './useBudgetChoice'

const PRE_APPROVAL_OVER_CENTS = 75_00

export function ReimbursementForm({
  reimbursement,
  submitLabel,
  isPending,
  error,
  onSubmit,
  children,
}: {
  reimbursement?: FinanceRequestDetails
  submitLabel: string
  isPending: boolean
  error: ErrorModel | Error | null
  onSubmit: (fields: ReimbursementFieldsWritable) => void
  children?: ReactNode
}) {
  const options = useQuery(getNewRequestFormOptions())
  const { budgets, budgetId, setBudgetId } = useBudgetChoice(reimbursement?.budget)
  const [description, setDescription] = useState(reimbursement?.description ?? '')
  const [total, setTotal] = useState(dollarsFromCents(reimbursement?.requestedCents))
  const [purchasedOn, setPurchasedOn] = useState(reimbursement?.purchasedOn ?? '')
  const [typedAddress, setTypedAddress] = useState(reimbursement?.voucher?.mailingAddress)
  const mailingAddress = typedAddress ?? options.data?.lastMailingAddress ?? ''
  const [preApproved, setPreApproved] = useState(reimbursement?.preApproved ?? false)

  const totalCents = centsFromDollars(total) ?? 0
  const isMorale = budgets.find((b) => String(b.id) === budgetId)?.lineItem === 'Morale'
  const asksForPreApproval = totalCents > PRE_APPROVAL_OVER_CENTS && !isMorale

  function submit(e: FormEvent) {
    e.preventDefault()
    onSubmit({
      budgetId: Number(budgetId),
      description: description.trim(),
      totalCents,
      purchasedOn,
      mailingAddress: mailingAddress.trim(),
      preApproved: asksForPreApproval && preApproved,
    })
  }

  return (
    <>
      {options.error && <ErrorText>{errorMessage(options.error)}</ErrorText>}
      <form className="flex flex-col gap-4" onSubmit={submit}>
        <Field label="What did you buy?">
          <Input
            required
            minLength={3}
            maxLength={500}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </Field>
        <div className="flex flex-wrap gap-4">
          <Field label="Total ($)" hint="Leave out sales tax, except on prepared meals.">
            <Input
              type="number"
              required
              min="0.01"
              max="100000"
              step="0.01"
              inputMode="decimal"
              value={total}
              onChange={(e) => setTotal(e.target.value)}
            />
          </Field>
          <Field label="Purchase date" hint="The date on your receipt.">
            <Input type="date" required value={purchasedOn} onChange={(e) => setPurchasedOn(e.target.value)} />
          </Field>
        </div>
        <Field label="Budget">
          <BudgetSelect budgets={budgets} value={budgetId} onChange={setBudgetId} />
        </Field>
        {asksForPreApproval && (
          <label className="flex items-start gap-2.5">
            <input
              type="checkbox"
              className="mt-1 accent-blue"
              checked={preApproved}
              onChange={(e) => setPreApproved(e.target.checked)}
            />
            Finance approved this before I bought it (expected over $75)
          </label>
        )}
        <Field label="Mailing address" hint="Where the check is sent.">
          <Textarea
            rows={2}
            required
            minLength={5}
            maxLength={500}
            autoComplete="street-address"
            value={mailingAddress}
            onChange={(e) => setTypedAddress(e.target.value)}
          />
        </Field>
        {children}
        <div>
          <Button type="submit" busy={isPending} disabled={!options.data}>
            {submitLabel}
          </Button>
        </div>
        {error && <ErrorText>{errorMessage(error)}</ErrorText>}
      </form>
    </>
  )
}

import { useQuery } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import {
  errorMessage,
  getNewRequestFormOptions,
  type ErrorModel,
  type FinanceRequestDetails,
  type OrderFieldsWritable,
} from '../api/client'
import { Button } from '../ui/Button'
import { ErrorText, Field, Input } from '../ui/FormControls'
import { BudgetSelect } from './BudgetSelect'
import { centsFromDollars, dollarsFromCents, formatCents } from './requests'
import { useBudgetChoice } from './useBudgetChoice'
import { VENDOR_NAMES, vendorFromProductUrl } from './vendors'

export function OrderForm({
  order,
  submitLabel,
  isPending,
  error,
  onSubmit,
}: {
  order?: FinanceRequestDetails
  submitLabel: string
  isPending: boolean
  error: ErrorModel | null
  onSubmit: (fields: OrderFieldsWritable) => void
}) {
  const options = useQuery(getNewRequestFormOptions())
  const { budgets, budgetId, setBudgetId } = useBudgetChoice(order?.budget)
  const [productUrl, setProductUrl] = useState(order?.productUrl ?? '')
  const [description, setDescription] = useState(order?.description ?? '')
  const [typedVendor, setTypedVendor] = useState(() =>
    order?.vendor === vendorFromProductUrl(order?.productUrl ?? '') ? undefined : order?.vendor,
  )
  const vendor = typedVendor ?? vendorFromProductUrl(productUrl)
  const [unitCost, setUnitCost] = useState(dollarsFromCents(order?.unitCostCents))
  const [quantity, setQuantity] = useState(String(order?.quantity ?? 1))
  const totalCents = (centsFromDollars(unitCost) ?? 0) * Number(quantity)

  function submit(e: FormEvent) {
    e.preventDefault()
    onSubmit({
      budgetId: Number(budgetId),
      productUrl: productUrl.trim(),
      description: description.trim(),
      vendor: vendor.trim(),
      unitCostCents: centsFromDollars(unitCost) ?? 0,
      quantity: Number(quantity),
    })
  }

  return (
    <>
      {options.error && <ErrorText>{errorMessage(options.error)}</ErrorText>}
      <form className="flex flex-col gap-4" onSubmit={submit}>
        <Field label="Product link">
          <Input
            type="url"
            required
            maxLength={2000}
            placeholder="https://"
            value={productUrl}
            onChange={(e) => setProductUrl(e.target.value)}
          />
        </Field>
        <Field label="Item" hint="Include the size, color or part number if there's a choice.">
          <Input
            required
            minLength={3}
            maxLength={500}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </Field>
        <Field label="Vendor">
          <Input
            required
            maxLength={100}
            list="vendor-names"
            value={vendor}
            onChange={(e) => setTypedVendor(e.target.value)}
          />
        </Field>
        <datalist id="vendor-names">
          {VENDOR_NAMES.map((name) => (
            <option key={name} value={name} />
          ))}
        </datalist>
        <div className="flex gap-4">
          <Field label="Unit cost ($)">
            <Input
              type="number"
              required
              min="0.01"
              max="100000"
              step="0.01"
              inputMode="decimal"
              value={unitCost}
              onChange={(e) => setUnitCost(e.target.value)}
            />
          </Field>
          <Field label="Quantity">
            <Input
              type="number"
              required
              min="1"
              max="10000"
              step="1"
              inputMode="numeric"
              value={quantity}
              onChange={(e) => setQuantity(e.target.value)}
            />
          </Field>
        </div>
        <Field label="Budget">
          <BudgetSelect budgets={budgets} value={budgetId} onChange={setBudgetId} />
        </Field>
        <div className="flex items-center gap-4">
          <Button type="submit" busy={isPending} disabled={!options.data}>
            {submitLabel}
          </Button>
          {totalCents > 0 && <span className="text-gray-500">{formatCents(totalCents)} before shipping and tax</span>}
        </div>
        {error && <ErrorText>{errorMessage(error)}</ErrorText>}
      </form>
    </>
  )
}

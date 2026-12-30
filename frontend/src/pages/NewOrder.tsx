import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { createOrderMutation, errorMessage, getNewRequestFormOptions } from '../api/client'
import { BudgetSelect } from '../finance/BudgetSelect'
import { rememberBudget, rememberedBudget } from '../finance/rememberedBudget'
import { centsFromDollars, formatCents, showUpdatedRequest } from '../finance/requests'
import { VENDOR_NAMES, vendorFromProductUrl } from '../finance/vendors'
import { BackButton } from '../ui/BackButton'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { ErrorText, Field, Input } from '../ui/FormControls'
import { PageHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'
import { textLinkClassName } from '../ui/sharedClassNames'

export function NewOrder() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const options = useQuery(getNewRequestFormOptions())
  const budgets = options.data?.budgets ?? []
  const [chosenBudgetId, setChosenBudgetId] = useState<string | null>(null)
  const budgetId = chosenBudgetId ?? rememberedBudget(budgets)
  const [productUrl, setProductUrl] = useState('')
  const [description, setDescription] = useState('')
  const [typedVendor, setTypedVendor] = useState<string | null>(null)
  const vendor = typedVendor ?? vendorFromProductUrl(productUrl)
  const [unitCost, setUnitCost] = useState('')
  const [quantity, setQuantity] = useState('1')
  const totalCents = (centsFromDollars(unitCost) ?? 0) * Number(quantity)

  const create = useMutation({
    ...createOrderMutation(),
    onSuccess: (order) => {
      rememberBudget(budgetId)
      showUpdatedRequest(queryClient, order)
      void navigate(`/requests/${order.id}`, { replace: true })
    },
  })

  function submit(e: FormEvent) {
    e.preventDefault()
    create.mutate({
      body: {
        budgetId: Number(budgetId),
        productUrl: productUrl.trim(),
        description: description.trim(),
        vendor: vendor.trim(),
        unitCostCents: centsFromDollars(unitCost) ?? 0,
        quantity: Number(quantity),
      },
    })
  }

  return (
    <Page>
      <BackButton to="/requests" label="Back to FinOps" />
      <Card>
        <div>
          <PageHeading>New order</PageHeading>
          <p className="text-gray-500">
            Already paid for it?{' '}
            <Link to="/requests/new/reimbursement" replace className={textLinkClassName}>
              Request a reimbursement
            </Link>
          </p>
        </div>
        {options.data?.orderNotice && <Notice className="whitespace-pre-line">{options.data.orderNotice}</Notice>}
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
            <BudgetSelect budgets={budgets} value={budgetId} onChange={setChosenBudgetId} />
          </Field>
          <div className="flex items-center gap-4">
            <Button type="submit" busy={create.isPending} disabled={!options.data}>
              Submit order
            </Button>
            {totalCents > 0 && <span className="text-gray-500">{formatCents(totalCents)} before shipping and tax</span>}
          </div>
          {create.error && <ErrorText>{errorMessage(create.error)}</ErrorText>}
        </form>
      </Card>
    </Page>
  )
}

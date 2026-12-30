import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { createReimbursement, errorMessage, getNewRequestFormOptions } from '../api/client'
import { BudgetSelect } from '../finance/BudgetSelect'
import { ChosenReceiptPreviews } from '../finance/ChosenReceiptPreviews'
import { rememberBudget, rememberedBudget } from '../finance/rememberedBudget'
import { RECEIPT_FILE_TYPES, uploadReceipts } from '../finance/receiptFiles'
import { centsFromDollars, showUpdatedRequest } from '../finance/requests'
import { BackButton } from '../ui/BackButton'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { ErrorText, Field, Input, Textarea } from '../ui/FormControls'
import { PageHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'
import { textLinkClassName } from '../ui/sharedClassNames'
import { useAuth } from '../useAuth'

const PRE_APPROVAL_OVER_CENTS = 75_00

export function NewReimbursement() {
  const { state } = useAuth()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const options = useQuery(getNewRequestFormOptions())
  const budgets = options.data?.budgets ?? []
  const [chosenBudgetId, setChosenBudgetId] = useState<string | null>(null)
  const budgetId = chosenBudgetId ?? rememberedBudget(budgets)
  const [description, setDescription] = useState('')
  const [total, setTotal] = useState('')
  const [purchasedOn, setPurchasedOn] = useState('')
  const [typedAddress, setTypedAddress] = useState<string | null>(null)
  const mailingAddress = typedAddress ?? options.data?.lastMailingAddress ?? ''
  const [preApproved, setPreApproved] = useState(false)
  const [receipts, setReceipts] = useState<File[]>([])

  const totalCents = centsFromDollars(total) ?? 0
  const isMorale = budgets.find((b) => String(b.id) === budgetId)?.lineItem === 'Morale'
  const asksForPreApproval = totalCents > PRE_APPROVAL_OVER_CENTS && !isMorale

  const create = useMutation({
    mutationFn: async () => {
      const { data: created } = await createReimbursement({
        body: {
          budgetId: Number(budgetId),
          description: description.trim(),
          totalCents,
          purchasedOn,
          mailingAddress: mailingAddress.trim(),
          preApproved: asksForPreApproval && preApproved,
        },
        throwOnError: true,
      })
      try {
        return { request: (await uploadReceipts(created.id, receipts)) ?? created, receiptError: undefined }
      } catch (e) {
        return { request: created, receiptError: errorMessage(e) }
      }
    },
    onSuccess: ({ request, receiptError }) => {
      rememberBudget(budgetId)
      showUpdatedRequest(queryClient, request)
      void navigate(`/requests/${request.id}`, { replace: true, state: { receiptError } })
    },
  })

  if (state.status !== 'signed-in') return null

  function submit(e: FormEvent) {
    e.preventDefault()
    create.mutate()
  }

  return (
    <Page>
      <BackButton to="/requests" label="Back to FinOps" />
      <Card>
        <div>
          <PageHeading>New reimbursement</PageHeading>
          <p className="text-gray-500">
            Haven't bought it yet?{' '}
            <Link to="/requests/new/order" replace className={textLinkClassName}>
              Request an order
            </Link>
          </p>
        </div>
        {!state.user.profile && (
          <Notice>
            <a className={textLinkClassName} href={state.config.portalUrl}>
              Finish your portal profile
            </a>{' '}
            first: the voucher needs your full name and NUID.
          </Notice>
        )}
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
            <BudgetSelect budgets={budgets} value={budgetId} onChange={setChosenBudgetId} />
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
          <Field
            label="Itemized receipt"
            hint="An image or PDF. You can add it later, but finance won't review the request until you do."
          >
            <Input
              type="file"
              className="file:mr-3 file:border file:border-ink file:px-2.5 file:py-1 file:font-mono file:text-[0.8125rem] file:font-bold hover:file:border-blue hover:file:bg-blue hover:file:text-white"
              accept={RECEIPT_FILE_TYPES}
              multiple
              onChange={(e) => setReceipts([...(e.target.files ?? [])])}
            />
          </Field>
          <ChosenReceiptPreviews files={receipts} />
          <div>
            <Button type="submit" busy={create.isPending} disabled={!options.data}>
              Submit reimbursement
            </Button>
          </div>
          {create.error && <ErrorText>{errorMessage(create.error)}</ErrorText>}
        </form>
      </Card>
    </Page>
  )
}

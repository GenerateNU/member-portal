import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { Link, useNavigate } from 'react-router'
import { createReimbursement, type ReimbursementFieldsWritable } from '../api/client'
import { ChosenReceiptPreviews } from '../finance/ChosenReceiptPreviews'
import { rememberBudget } from '../finance/rememberedBudget'
import { RECEIPT_FILE_TYPES, uploadReceipts } from '../finance/receiptFiles'
import { ReimbursementForm } from '../finance/ReimbursementForm'
import { showUpdatedRequest } from '../finance/requests'
import { BackButton } from '../ui/BackButton'
import { Card } from '../ui/Card'
import { Field, Input } from '../ui/FormControls'
import { PageHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'
import { textLinkClassName } from '../ui/sharedClassNames'
import { useAuth } from '../useAuth'

export function NewReimbursement() {
  const { state } = useAuth()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [receipts, setReceipts] = useState<File[]>([])

  const create = useMutation({
    mutationFn: async (body: ReimbursementFieldsWritable) => {
      const { data: created } = await createReimbursement({ body, throwOnError: true })
      const { updated, failureMessage } = await uploadReceipts(created.id, receipts)
      return { request: updated ?? created, receiptError: failureMessage }
    },
    onSuccess: ({ request, receiptError }) => {
      rememberBudget(String(request.budget.id))
      showUpdatedRequest(queryClient, request)
      void navigate(`/requests/${request.id}`, { replace: true, state: { receiptError } })
    },
  })

  if (state.status !== 'signed-in') return null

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
        <ReimbursementForm
          submitLabel="Submit reimbursement"
          isPending={create.isPending}
          error={create.error}
          onSubmit={(fields) => create.mutate(fields)}
        >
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
        </ReimbursementForm>
      </Card>
    </Page>
  )
}

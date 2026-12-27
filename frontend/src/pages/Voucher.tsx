import { useQueries, useQuery, type UseQueryResult } from '@tanstack/react-query'
import { useState } from 'react'
import { useParams } from 'react-router'
import { errorMessage, getFinanceRequestOptions, type Receipt } from '../api/client'
import { fetchReceiptPages } from '../finance/receiptPages'
import { formatDateOnly, requestAmount } from '../finance/requests'
import { Spinner } from '../Skeleton'
import { BackButton } from '../ui/BackButton'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { Detail, DetailList } from '../ui/DetailList'
import { ErrorText } from '../ui/FormControls'
import { PageHeading, SectionHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'

const cellClassName = 'border border-ink px-3 py-2 text-left'

export function Voucher() {
  const requestId = Number(useParams().requestId)
  const [today] = useState(() => new Date().toLocaleDateString())
  const query = useQuery(getFinanceRequestOptions({ path: { requestId } }))
  const receiptPages = useQueries({
    queries: (query.data?.receipts ?? []).map((receipt) => ({
      queryKey: ['receipt-pages', requestId, receipt.id],
      queryFn: () => fetchReceiptPages(requestId, receipt),
      staleTime: Infinity,
    })),
  })
  if (query.isPending) return <Page aria-busy="true" />
  if (query.isError || !query.data.voucher) {
    return (
      <Page>
        <ErrorText>{query.isError ? errorMessage(query.error) : 'Only reimbursements have vouchers.'}</ErrorText>
      </Page>
    )
  }
  const request = query.data
  const voucher = query.data.voucher
  const failedReceipts = request.receipts.filter((_, index) => receiptPages[index]?.isError)

  return (
    <Page className="print:max-w-none print:p-0">
      <div className="flex items-center gap-4 print:hidden">
        <BackButton to={`/requests/${request.id}`} label="Back to request" />
        <Button busy={receiptPages.some((pages) => pages.isPending)} onClick={() => window.print()}>
          Print or save as PDF
        </Button>
      </div>
      {!voucher.supervisor && (
        <Notice className="print:hidden">No supervisor is set. Add one under Finance, Budgets and settings.</Notice>
      )}
      {failedReceipts.length > 0 && (
        <Notice className="print:hidden">
          These receipts couldn't be shown, so attach them separately:{' '}
          {failedReceipts.map((r) => r.filename).join(', ')}.
        </Notice>
      )}
      <Card className="print:border-0 print:p-0">
        <PageHeading>Expense voucher {request.number}</PageHeading>
        <DetailList>
          <Detail term="Date">{today}</Detail>
          <Detail term="Payee">{voucher.payeeName}</Detail>
          <Detail term="NUID">{voucher.payeeNuid}</Detail>
          <Detail term="Email">{request.requesterEmail}</Detail>
          <Detail term="Mailing address">{voucher.mailingAddress}</Detail>
          <Detail term="Expense">{request.description}</Detail>
          <Detail term="Transaction date">{request.purchasedOn && formatDateOnly(request.purchasedOn)}</Detail>
          <Detail term="Budget">
            {request.budget.team}, {request.budget.lineItem} ({request.budget.code})
          </Detail>
        </DetailList>
        <table className="w-full border-collapse">
          <thead>
            <tr>
              {['Index code', 'Account code', 'Amount'].map((heading) => (
                <th key={heading} className={cellClassName}>
                  {heading}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            <tr>
              <td className={cellClassName}>{voucher.indexCode}</td>
              <td className={cellClassName}>{voucher.accountCode}</td>
              <td className={cellClassName}>{requestAmount(request)}</td>
            </tr>
          </tbody>
        </table>
        <div className="mt-8 grid grid-cols-2 gap-8">
          <SignatureLine label="Payee" name={voucher.payeeName} />
          <SignatureLine label="Supervisor" name={voucher.supervisor} />
        </div>
      </Card>
      {request.receipts.map((receipt, index) => (
        <ReceiptPages key={receipt.id} receipt={receipt} pages={receiptPages[index]!} />
      ))}
    </Page>
  )
}

function SignatureLine({ label, name }: { label: string; name: string }) {
  return (
    <div className="border-t border-ink pt-2">
      <p>{name || '\u00a0'}</p>
      <p className="text-sm text-gray-500">{label} signature and date</p>
    </div>
  )
}

function ReceiptPages({ receipt, pages }: { receipt: Receipt; pages: UseQueryResult<string[]> }) {
  if (!pages.data) {
    return (
      <Card className="break-before-page print:border-0 print:p-0">
        <SectionHeading>{receipt.filename}</SectionHeading>
        {pages.error ? <ErrorText>{errorMessage(pages.error)}</ErrorText> : <Spinner />}
      </Card>
    )
  }
  return pages.data.map((image, index) => {
    const title = pages.data.length > 1 ? `${receipt.filename}, page ${index + 1}` : receipt.filename
    return (
      <Card key={index} className="break-before-page print:border-0 print:p-0">
        <SectionHeading>{title}</SectionHeading>
        <img src={image} alt={`Receipt ${title}`} className="max-h-[85vh] self-start object-contain" />
      </Card>
    )
  })
}

import { useMutation } from '@tanstack/react-query'
import { useRef, useState } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { deleteReceiptMutation, errorMessage, type FinanceRequestDetails, type Receipt } from '../api/client'
import { Button } from '../ui/Button'
import { ErrorMessage } from '../ui/ErrorMessage'
import { textLinkClassName } from '../ui/sharedClassNames'
import { fetchReceiptFile, RECEIPT_FILE_TYPES, uploadReceipts } from './receiptFiles'
import { isAwaitingReview } from './requests'
import { useShowUpdatedRequest } from './useShowUpdatedRequest'

export function Receipts({ request, isRequester }: { request: FinanceRequestDetails; isRequester: boolean }) {
  const showUpdatedRequest = useShowUpdatedRequest()
  const navigate = useNavigate()
  const location = useLocation()
  const fileInput = useRef<HTMLInputElement>(null)
  const [failureMessage, setFailureMessage] = useState<string>()
  const canChange = isRequester && isAwaitingReview(request.status)
  const upload = useMutation({
    mutationFn: (files: File[]) => uploadReceipts(request.id, files),
    onMutate: () => setFailureMessage(undefined),
    onSuccess: ({ updated, failureMessage }) => {
      if (updated) showUpdatedRequest(updated)
      if (failureMessage) setFailureMessage(failureMessage)
    },
  })
  const remove = useMutation({
    ...deleteReceiptMutation(),
    onMutate: () => setFailureMessage(undefined),
    onSuccess: showUpdatedRequest,
    onError: (error) => setFailureMessage(errorMessage(error)),
  })

  return (
    <>
      {request.receipts.length === 0 ? (
        <p className="text-gray-500">No receipts.</p>
      ) : (
        <ul className="flex flex-col gap-4">
          {request.receipts.map((receipt) => (
            <li key={receipt.id} className="flex flex-col gap-2">
              <div className="flex items-center justify-between gap-4">
                <OpenReceiptButton requestId={request.id} receipt={receipt} />
                {canChange && (
                  <Button
                    variant="secondary"
                    size="small"
                    busy={remove.isPending && remove.variables.path.receiptId === receipt.id}
                    disabled={remove.isPending}
                    onClick={() => remove.mutate({ path: { requestId: request.id, receiptId: receipt.id } })}
                  >
                    Remove
                  </Button>
                )}
              </div>
              {receipt.previewUrl && (
                <iframe
                  src={receipt.previewUrl}
                  title={`Preview of ${receipt.filename}`}
                  loading="lazy"
                  allow="fullscreen"
                  className="h-120 w-full border border-gray-200"
                />
              )}
            </li>
          ))}
        </ul>
      )}
      {request.receiptsFolderUrl && (
        <a className={textLinkClassName} href={request.receiptsFolderUrl} target="_blank" rel="noreferrer">
          Open folder in Google Drive
        </a>
      )}
      {canChange && (
        <div>
          <input
            ref={fileInput}
            type="file"
            className="hidden"
            accept={RECEIPT_FILE_TYPES}
            multiple
            aria-label="Receipt files"
            onChange={(e) => {
              const files = [...(e.target.files ?? [])]
              e.target.value = ''
              if (!files.length) return
              upload.mutate(files, {
                onSuccess: ({ failureMessage }) => {
                  if (failureMessage) return
                  void navigate('.', { replace: true, state: { ...location.state, receiptError: undefined } })
                },
              })
            }}
          />
          <Button busy={upload.isPending} onClick={() => fileInput.current?.click()}>
            Upload receipt
          </Button>
        </div>
      )}
      {failureMessage && (
        <div className="whitespace-pre-line">
          <ErrorMessage role="alert" error={failureMessage} />
        </div>
      )}
    </>
  )
}

function OpenReceiptButton({ requestId, receipt }: { requestId: string; receipt: Receipt }) {
  const [failure, setFailure] = useState<unknown>(null)

  async function open() {
    setFailure(null)
    // Opened before the download, or the browser blocks it as a pop-up.
    const tab = window.open('', '_blank')
    try {
      const url = URL.createObjectURL(await fetchReceiptFile(requestId, receipt.id))
      if (tab) tab.location.href = url
      setTimeout(() => URL.revokeObjectURL(url), 60_000)
    } catch (e) {
      tab?.close()
      setFailure(e)
    }
  }

  return (
    <div className="min-w-0">
      <Button variant="link" className="block max-w-full truncate" onClick={() => void open()}>
        {receipt.filename}
      </Button>
      <ErrorMessage role="alert" error={failure} />
    </div>
  )
}

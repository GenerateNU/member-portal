import { downloadReceipt, errorMessage, uploadReceipt, type FinanceRequestDetails } from '../api/client'
import { compressPdf } from './compressPdf'
import { drawAsJpeg } from './drawAsJpeg'

export const RECEIPT_FILE_TYPES = 'image/*,application/pdf'
const IMAGE_TYPES_THE_API_ACCEPTS = ['image/jpeg', 'image/png', 'image/webp']

async function compressImage(file: File): Promise<File> {
  const { blob } = await drawAsJpeg(file)
  if (blob.size >= file.size && IMAGE_TYPES_THE_API_ACCEPTS.includes(file.type)) return file
  return new File([blob], file.name.replace(/\.[^.]+$/, '') + '.jpg', { type: 'image/jpeg' })
}

async function compressReceipt(file: File): Promise<File> {
  try {
    if (file.type.startsWith('image/')) return await compressImage(file)
    if (file.type === 'application/pdf') return await compressPdf(file)
  } catch {
    // The browser can't read this file: let the API decide whether to accept it.
  }
  return file
}

export async function uploadReceipts(
  requestId: number,
  files: File[],
): Promise<{ updated?: FinanceRequestDetails; failureMessage?: string }> {
  let updated: FinanceRequestDetails | undefined
  const failures: string[] = []
  for (const file of files) {
    try {
      const body = { file: await compressReceipt(file) }
      updated = (await uploadReceipt({ path: { requestId }, body, throwOnError: true })).data
    } catch (e) {
      failures.push(`${file.name} didn't upload: ${errorMessage(e)}`)
    }
  }
  return { updated, failureMessage: failures.join('\n') || undefined }
}

export async function fetchReceiptFile(requestId: number, receiptId: number): Promise<Blob> {
  const { data } = await downloadReceipt({ path: { requestId, receiptId }, parseAs: 'blob', throwOnError: true })
  return data as Blob
}

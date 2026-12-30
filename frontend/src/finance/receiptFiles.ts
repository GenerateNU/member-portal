import { downloadReceipt, uploadReceipt, type FinanceRequestDetails } from '../api/client'
import { compressPdf } from './compressPdf'
import { drawAsJpeg } from './drawAsJpeg'

export const RECEIPT_FILE_TYPES = 'image/*,application/pdf'

async function compressImage(file: File): Promise<File> {
  const { blob } = await drawAsJpeg(file)
  if (blob.size >= file.size && file.type !== 'image/heic') return file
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

export async function uploadReceipts(requestId: number, files: File[]): Promise<FinanceRequestDetails | undefined> {
  let updated: FinanceRequestDetails | undefined
  for (const file of files) {
    updated = (
      await uploadReceipt({ path: { requestId }, body: { file: await compressReceipt(file) }, throwOnError: true })
    ).data
  }
  return updated
}

export async function fetchReceiptFile(requestId: number, receiptId: number): Promise<Blob> {
  const { data } = await downloadReceipt({ path: { requestId, receiptId }, parseAs: 'blob', throwOnError: true })
  return data as Blob
}

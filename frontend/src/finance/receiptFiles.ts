import { downloadReceipt, uploadReceipt, type FinanceRequestDetails } from '../api/client'

export const RECEIPT_FILE_TYPES = 'image/*,application/pdf'

const LONGEST_IMAGE_SIDE = 2000
const JPEG_QUALITY = 0.8

async function shrinkImage(file: File): Promise<File> {
  if (!file.type.startsWith('image/')) return file
  try {
    const image = await createImageBitmap(file)
    const scale = Math.min(1, LONGEST_IMAGE_SIDE / Math.max(image.width, image.height))
    const canvas = document.createElement('canvas')
    canvas.width = Math.round(image.width * scale)
    canvas.height = Math.round(image.height * scale)
    const context = canvas.getContext('2d')!
    context.fillStyle = 'white'
    context.fillRect(0, 0, canvas.width, canvas.height)
    context.drawImage(image, 0, 0, canvas.width, canvas.height)
    image.close()
    const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', JPEG_QUALITY))
    if (!blob || (blob.size >= file.size && file.type !== 'image/heic')) return file
    return new File([blob], file.name.replace(/\.[^.]+$/, '') + '.jpg', { type: 'image/jpeg' })
  } catch {
    // The browser can't decode this format: let the API decide whether to accept it.
    return file
  }
}

export async function uploadReceipts(requestId: number, files: File[]): Promise<FinanceRequestDetails | undefined> {
  let updated: FinanceRequestDetails | undefined
  for (const file of files) {
    updated = (
      await uploadReceipt({ path: { requestId }, body: { file: await shrinkImage(file) }, throwOnError: true })
    ).data
  }
  return updated
}

export async function fetchReceiptFile(requestId: number, receiptId: number): Promise<Blob> {
  const { data } = await downloadReceipt({ path: { requestId, receiptId }, parseAs: 'blob', throwOnError: true })
  return data as Blob
}

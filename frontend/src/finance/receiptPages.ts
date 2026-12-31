import type { Receipt } from '../api/client'
import { fetchReceiptFile } from './receiptFiles'

const PDF_PAGE_WIDTH_PIXELS = 1600

export async function fetchReceiptPages(requestId: string, receipt: Receipt): Promise<string[]> {
  const file = await fetchReceiptFile(requestId, receipt.id)
  return receipt.contentType === 'application/pdf' ? imagesFromPdf(file) : [await dataUrlFromBlob(file)]
}

async function imagesFromPdf(file: Blob): Promise<string[]> {
  const [pdfjs, worker] = await Promise.all([import('pdfjs-dist'), import('pdfjs-dist/build/pdf.worker.min.mjs?url')])
  pdfjs.GlobalWorkerOptions.workerSrc = worker.default
  const loading = pdfjs.getDocument({
    data: await file.arrayBuffer(),
    wasmUrl: '/pdfjs/wasm/',
    cMapUrl: '/pdfjs/cmaps/',
    standardFontDataUrl: '/pdfjs/standard_fonts/',
  })
  try {
    const pdf = await loading.promise
    const images: string[] = []
    for (let number = 1; number <= pdf.numPages; number++) {
      const page = await pdf.getPage(number)
      const viewport = page.getViewport({ scale: PDF_PAGE_WIDTH_PIXELS / page.getViewport({ scale: 1 }).width })
      const canvas = document.createElement('canvas')
      canvas.width = Math.ceil(viewport.width)
      canvas.height = Math.ceil(viewport.height)
      await page.render({ canvas, viewport }).promise
      images.push(canvas.toDataURL('image/jpeg', 0.9))
    }
    return images
  } finally {
    await loading.destroy()
  }
}

function dataUrlFromBlob(blob: Blob) {
  return new Promise<string>((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(reader.result as string)
    reader.onerror = () => reject(reader.error)
    reader.readAsDataURL(blob)
  })
}

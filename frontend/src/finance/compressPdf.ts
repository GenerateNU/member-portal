import type { PDFRawStream } from 'pdf-lib'
import { drawAsJpeg } from './drawAsJpeg'

export async function compressPdf(file: File): Promise<File> {
  const { PDFArray, PDFDocument, PDFName, PDFRawStream } = await import('pdf-lib')
  const pdf = await PDFDocument.load(await file.arrayBuffer(), { updateMetadata: false })
  const { context } = pdf

  function isPlainJpeg({ dict }: PDFRawStream) {
    const has = (key: string) => dict.has(PDFName.of(key))
    return (
      dict.lookup(PDFName.of('Subtype')) === PDFName.of('Image') &&
      dict.lookup(PDFName.of('Filter')) === PDFName.of('DCTDecode') &&
      // These describe the original pixels or colors, so they would be wrong for the new image.
      !has('Decode') &&
      !has('Mask') &&
      !has('SMask')
    )
  }

  function isRgbOrGray(colorSpace: unknown): boolean {
    if (colorSpace === PDFName.of('DeviceRGB') || colorSpace === PDFName.of('DeviceGray')) return true
    if (!(colorSpace instanceof PDFArray) || colorSpace.lookup(0) !== PDFName.of('ICCBased')) return false
    const profile = colorSpace.lookup(1)
    return profile instanceof PDFRawStream && ['1', '3'].includes(String(profile.dict.lookup(PDFName.of('N'))))
  }

  const indirectObjects = context.enumerateIndirectObjects()
  const imagesUsedAsMasks = new Set(
    indirectObjects.flatMap(([, object]) =>
      object instanceof PDFRawStream ? [object.dict.get(PDFName.of('SMask')), object.dict.get(PDFName.of('Mask'))] : [],
    ),
  )

  for (const [ref, object] of indirectObjects) {
    if (imagesUsedAsMasks.has(ref)) continue
    if (!(object instanceof PDFRawStream) || !isPlainJpeg(object)) continue
    if (!isRgbOrGray(object.dict.lookup(PDFName.of('ColorSpace')))) continue
    const original = object.getContents()
    const smaller = await drawAsJpeg(new Blob([withoutExif(original)], { type: 'image/jpeg' })).catch(() => null)
    if (!smaller || smaller.blob.size >= original.length) continue
    const dict = object.dict.clone(context)
    dict.delete(PDFName.of('DecodeParms'))
    dict.set(PDFName.of('Width'), context.obj(smaller.width))
    dict.set(PDFName.of('Height'), context.obj(smaller.height))
    dict.set(PDFName.of('ColorSpace'), PDFName.of('DeviceRGB'))
    dict.set(PDFName.of('BitsPerComponent'), context.obj(8))
    const content = new Uint8Array(await smaller.blob.arrayBuffer())
    dict.set(PDFName.of('Length'), context.obj(content.length))
    context.assign(ref, PDFRawStream.of(dict, content))
  }

  const compressed = new Uint8Array(await pdf.save())
  return compressed.length < file.size ? new File([compressed], file.name, { type: file.type }) : file
}

// PDF viewers ignore a photo's EXIF rotation but browsers apply it, which would turn the page sideways.
function withoutExif(jpeg: Uint8Array): Uint8Array<ArrayBuffer> {
  const copy = new Uint8Array(jpeg)
  const marker = [0x45, 0x78, 0x69, 0x66, 0, 0]
  const start = copy.subarray(0, 65536).findIndex((_, i) => marker.every((byte, offset) => copy[i + offset] === byte))
  if (start >= 0) copy.fill(0, start, start + marker.length)
  return copy
}

const LONGEST_SIDE = 2000
const NARROWEST_SIDE_OF_LONG_IMAGE = 1000
const MAX_CANVAS_SIDE = 16384
const JPEG_QUALITY = 0.8

export async function drawAsJpeg(source: Blob): Promise<{ blob: Blob; width: number; height: number }> {
  const image = await createImageBitmap(source)
  const longestSide = Math.max(image.width, image.height)
  const shortestSide = Math.min(image.width, image.height)
  const readableScale = Math.max(LONGEST_SIDE / longestSide, NARROWEST_SIDE_OF_LONG_IMAGE / shortestSide)
  const scale = Math.min(1, readableScale, MAX_CANVAS_SIDE / longestSide)
  const canvas = document.createElement('canvas')
  canvas.width = Math.max(1, Math.round(image.width * scale))
  canvas.height = Math.max(1, Math.round(image.height * scale))
  const context = canvas.getContext('2d')!
  context.fillStyle = 'white'
  context.fillRect(0, 0, canvas.width, canvas.height)
  context.drawImage(image, 0, 0, canvas.width, canvas.height)
  image.close()
  const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', JPEG_QUALITY))
  if (!blob) throw new Error("The browser couldn't save this image")
  return { blob, width: canvas.width, height: canvas.height }
}

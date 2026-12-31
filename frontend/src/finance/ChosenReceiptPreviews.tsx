import { useCallback, useState } from 'react'

export function ChosenReceiptPreviews({ files }: { files: File[] }) {
  if (files.length === 0) return null
  return (
    <ul className="flex flex-col gap-4">
      {files.map((file, index) => (
        <li key={`${index}-${file.name}-${file.lastModified}`} className="flex flex-col gap-1">
          <p className="truncate text-sm text-gray-500">{file.name}</p>
          <ChosenReceiptPreview file={file} />
        </li>
      ))}
    </ul>
  )
}

function ChosenReceiptPreview({ file }: { file: File }) {
  const [cannotShow, setCannotShow] = useState(false)
  const showFile = useCallback(
    (element: HTMLImageElement | HTMLIFrameElement | null) => {
      if (!element) return
      const url = URL.createObjectURL(file)
      element.src = url
      return () => URL.revokeObjectURL(url)
    },
    [file],
  )

  if (cannotShow) return <p className="text-sm text-gray-500">Your browser can't preview this file.</p>
  if (file.type === 'application/pdf') {
    return <iframe ref={showFile} title={`Preview of ${file.name}`} className="h-96 w-full border border-gray-200" />
  }
  return (
    <img
      ref={showFile}
      alt={`Preview of ${file.name}`}
      className="max-h-96 self-start border border-gray-200 object-contain"
      onError={() => setCannotShow(true)}
    />
  )
}

import { useQuery } from '@tanstack/react-query'
import { ExternalLinkIcon } from 'lucide-react'
import { useState } from 'react'
import { getProductPreview, getProductPreviewQueryKey } from '../api/client'
import { SkeletonGroup, SkeletonLine } from '../Skeleton'

export function ProductPreview({ requestId, productUrl }: { requestId: number; productUrl: string }) {
  const { data: preview, isPending } = useQuery({
    queryKey: [...getProductPreviewQueryKey({ path: { requestId } }), productUrl],
    queryFn: async ({ signal }) => (await getProductPreview({ path: { requestId }, signal, throwOnError: true })).data,
    staleTime: Infinity,
    retry: false,
  })
  const [hasImageFailed, setHasImageFailed] = useState(false)
  const hostname = URL.canParse(productUrl) ? new URL(productUrl).hostname.replace(/^www\./, '') : productUrl
  const imageUrl = hasImageFailed ? undefined : preview?.imageUrl

  return (
    <a
      href={productUrl}
      target="_blank"
      rel="noreferrer"
      className="group flex flex-col border border-gray-300 hover:border-ink sm:flex-row"
    >
      {(isPending || imageUrl) && (
        <span className="h-48 flex-none border-b border-gray-200 p-3 sm:w-48 sm:border-r sm:border-b-0">
          {imageUrl && (
            <img
              src={imageUrl}
              alt=""
              referrerPolicy="no-referrer"
              className="size-full object-contain"
              onError={() => setHasImageFailed(true)}
            />
          )}
        </span>
      )}
      <span className="flex min-w-0 flex-1 flex-col gap-1 p-4">
        <span className="flex items-center justify-between gap-2 text-sm text-gray-500">
          <span className="truncate">{hostname}</span>
          <ExternalLinkIcon size={16} className="flex-none group-hover:text-ink" />
        </span>
        {isPending ? (
          <SkeletonGroup label="Loading product preview">
            <SkeletonLine width="12rem" height="1rem" />
            <SkeletonLine width="9rem" height="0.875rem" />
          </SkeletonGroup>
        ) : (
          <>
            <span className="line-clamp-2 font-semibold break-words group-hover:underline">
              {preview?.title ?? 'No preview available'}
            </span>
            {preview?.description && (
              <span className="line-clamp-3 text-sm break-words text-gray-500">{preview.description}</span>
            )}
          </>
        )}
      </span>
    </a>
  )
}

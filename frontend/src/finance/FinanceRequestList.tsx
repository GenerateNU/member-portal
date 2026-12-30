import { useInfiniteQuery } from '@tanstack/react-query'
import { useMemo, type ReactNode } from 'react'
import { Link, useLocation } from 'react-router'
import { listFinanceRequests, listFinanceRequestsInfiniteQueryKey, type ListFinanceRequestsData } from '../api/client'
import { formatDate } from '../dates'
import { SkeletonGroup, SkeletonLine } from '../Skeleton'
import { Button } from '../ui/Button'
import { ErrorMessage } from '../ui/ErrorMessage'
import { useLoadMoreOnScroll } from '../hooks/useLoadMoreOnScroll'
import { requestAmount } from './requests'
import { RequestStatusChip } from './RequestStatusChip'

export type RequestFilters = Omit<NonNullable<ListFinanceRequestsData['query']>, 'before' | 'limit'>

const rowClassName = 'flex flex-col gap-2 border-b border-gray-200 px-2 py-3 sm:flex-row sm:items-start sm:gap-4'

export function FinanceRequestList({
  filters,
  showRequester,
  empty,
}: {
  filters: RequestFilters
  showRequester?: boolean
  empty: ReactNode
}) {
  const { pathname, search } = useLocation()
  const requestsQuery = useInfiniteQuery({
    queryKey: listFinanceRequestsInfiniteQueryKey({ query: filters }),
    queryFn: async ({ pageParam, signal }) =>
      (await listFinanceRequests({ query: { ...filters, before: pageParam }, signal, throwOnError: true })).data,
    initialPageParam: undefined as number | undefined,
    getNextPageParam: (last) => last.nextBefore,
    placeholderData: (previous) => previous,
  })
  const requests = useMemo(() => requestsQuery.data?.pages.flatMap((p) => p.requests) ?? [], [requestsQuery.data])
  const { hasNextPage, isFetchingNextPage, isFetchNextPageError, fetchNextPage } = requestsQuery
  const listEndRef = useLoadMoreOnScroll<HTMLDivElement>(
    hasNextPage && !isFetchingNextPage && !isFetchNextPageError,
    fetchNextPage,
  )

  if (requestsQuery.isPending || (requestsQuery.isPlaceholderData && requests.length === 0))
    return <RequestListSkeleton />
  if (requestsQuery.isError && !requestsQuery.data) return <ErrorMessage role="alert" error={requestsQuery.error} />
  if (requests.length === 0) return <div className="text-gray-500">{empty}</div>

  return (
    <>
      <ul
        className="border-t border-gray-200 data-stale:opacity-60"
        data-stale={requestsQuery.isPlaceholderData || undefined}
        aria-busy={requestsQuery.isPlaceholderData}
      >
        {requests.map((r) => (
          <li key={r.id}>
            <Link
              to={`/requests/${r.id}`}
              state={{ openedFromPath: pathname + search }}
              className={`${rowClassName} hover:bg-gray-100`}
            >
              <span className="flex min-w-0 flex-1 flex-col leading-[1.3]">
                <span className="line-clamp-2 font-semibold break-words">{r.description}</span>
                <span className="text-sm/[1.3] text-gray-500">
                  {showRequester ? r.requesterName : formatDate(r.createdAt)} · {r.budget.team}
                </span>
              </span>
              <span className="flex flex-none items-center justify-between gap-1.5 sm:flex-col sm:items-end">
                <span className="font-mono text-sm leading-none font-bold">{requestAmount(r)}</span>
                <RequestStatusChip status={r.status} />
              </span>
            </Link>
          </li>
        ))}
      </ul>
      {isFetchingNextPage && <RequestListSkeleton />}
      {isFetchNextPageError && (
        <ErrorMessage role="alert" error={requestsQuery.error}>
          {' '}
          <Button variant="link" onClick={() => void fetchNextPage()}>
            Try again
          </Button>
        </ErrorMessage>
      )}
      <div ref={listEndRef} className="-mt-4" aria-hidden="true" />
    </>
  )
}

function RequestListSkeleton() {
  return (
    <SkeletonGroup label="Loading requests">
      <ul className="border-t border-gray-200">
        {['11rem', '8rem', '13rem'].map((width) => (
          <li key={width} className={rowClassName}>
            <span className="flex flex-1 flex-col">
              <SkeletonLine width={width} height="0.875rem" />
              <SkeletonLine width="16rem" height="0.75rem" />
            </span>
          </li>
        ))}
      </ul>
    </SkeletonGroup>
  )
}

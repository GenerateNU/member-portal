import { useInfiniteQuery } from '@tanstack/react-query'
import { useMemo, useRef, useState } from 'react'
import { listUsers, listUsersInfiniteQueryKey } from '../api/client'
import { useAuth } from '../useAuth'
import { Avatar } from '../Avatar'
import { formatDate } from '../dates'
import { useDebounced } from '../hooks/useDebounced'
import { useLoadMoreOnScroll } from '../hooks/useLoadMoreOnScroll'
import { SearchIcon, XIcon } from '../icons'
import { canViewAllMembers } from '../capabilities'
import { MemberLink } from '../MemberLink'
import { memberDisplayName } from '../names'
import { ROLE_LABELS } from '../roles'
import { Select } from '../Select'
import { SkeletonGroup, Skeleton, SkeletonLine, Spinner } from '../Skeleton'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { Chip } from '../ui/Chip'
import { ErrorMessage } from '../ui/ErrorMessage'
import { Input } from '../ui/FormControls'
import { PageHeading } from '../ui/Heading'
import { Page } from '../ui/Page'
import { fadeInClassName } from '../ui/sharedClassNames'

const PAGE_SIZE = 20

const SEARCH_DELAY_MS = 250

type Shown = 'all' | 'active'
const SHOWN_OPTIONS: { value: Shown; label: string }[] = [
  { value: 'all', label: 'All members' },
  { value: 'active', label: 'Active only' },
]

const memberListClassName = 'border-t border-gray-200'
const memberRowClassName = 'flex items-center gap-3 border-b border-gray-200 px-2 py-3'
const memberTextClassName = 'flex min-w-0 flex-1 flex-col leading-[1.3]'
const searchEndClassName = 'absolute top-1/2 right-1.5 grid size-7 -translate-y-1/2 place-items-center text-gray-500'

export function Members() {
  const { state } = useAuth()
  const [search, setSearch] = useState('')
  const debouncedSearch = useDebounced(search.trim(), SEARCH_DELAY_MS)

  const [shown, setShown] = useState<Shown>('all')
  const canSeeExpired = state.status === 'signed-in' && canViewAllMembers(state.user)

  const query = {
    q: debouncedSearch || undefined,
    limit: PAGE_SIZE,
    includeExpired: (canSeeExpired && shown === 'all') || undefined,
  }
  const usersQuery = useInfiniteQuery({
    queryKey: listUsersInfiniteQueryKey({ query }),
    queryFn: async ({ pageParam, signal }) =>
      (await listUsers({ query: { ...query, offset: pageParam }, signal, throwOnError: true })).data,
    initialPageParam: 0,
    getNextPageParam: (last) => last.nextOffset,
    // Keep showing the last results while a new search loads, instead of a skeleton.
    placeholderData: (previous) => previous,
  })

  // Offset paging can repeat someone if a member joins between pages: show each once.
  const members = useMemo(() => {
    const seen = new Set<number>()
    return (usersQuery.data?.pages ?? []).flatMap((p) => p.users).filter((u) => !seen.has(u.id) && seen.add(u.id))
  }, [usersQuery.data])

  const { hasNextPage, isFetchingNextPage, isFetchNextPageError, fetchNextPage } = usersQuery
  // Typing hasn't paused yet, or the new search's first page is still loading.
  const searching = search.trim() !== debouncedSearch || (usersQuery.isFetching && usersQuery.isPlaceholderData)

  const input = useRef<HTMLInputElement>(null)
  const canLoadMore = hasNextPage && !isFetchingNextPage && !isFetchNextPageError
  const listEndRef = useLoadMoreOnScroll<HTMLDivElement>(canLoadMore, fetchNextPage)

  if (state.status !== 'signed-in') return null

  return (
    <Page>
      <Card>
        <PageHeading>Members</PageHeading>
        <div className="flex flex-wrap gap-2">
          <div className="relative grow basis-64">
            <SearchIcon className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-gray-500" />
            <Input
              className="w-full px-10 [&::-webkit-search-cancel-button]:appearance-none"
              ref={input}
              type="search"
              aria-label="Search members"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Escape' && search) {
                  e.preventDefault()
                  setSearch('')
                }
              }}
              placeholder="Search by name"
              maxLength={100}
              autoComplete="off"
              spellCheck={false}
            />
            {searching ? (
              <span className={searchEndClassName} role="status" aria-label="Searching">
                <Spinner />
              </span>
            ) : (
              search && (
                <button
                  type="button"
                  className={`${searchEndClassName} hover:bg-gray-100 hover:text-ink focus-visible:outline-offset-0`}
                  aria-label="Clear search"
                  title="Clear search"
                  onClick={() => {
                    setSearch('')
                    input.current?.focus()
                  }}
                >
                  <XIcon />
                </button>
              )
            )}
          </div>
          {canSeeExpired && (
            <Select
              className="grow basis-40 sm:grow-0"
              label="Members shown"
              value={shown}
              options={SHOWN_OPTIONS}
              onChange={setShown}
            />
          )}
        </div>
        {usersQuery.isPending ? (
          <MembersSkeleton />
        ) : usersQuery.isError && !usersQuery.data ? (
          <ErrorMessage error={usersQuery.error} />
        ) : members.length === 0 ? (
          <p className="text-muted">{debouncedSearch ? `No members match “${debouncedSearch}”.` : 'No members yet.'}</p>
        ) : (
          <>
            <ul
              className={`${memberListClassName} ${fadeInClassName} data-stale:opacity-60`}
              aria-busy={usersQuery.isPlaceholderData}
              data-stale={usersQuery.isPlaceholderData || undefined}
            >
              {members.map((u) => {
                const name = memberDisplayName(u)
                const isMe = u.id === state.user.id
                return (
                  <li key={u.id}>
                    <MemberLink userId={u.id} isMe={isMe} className={`${memberRowClassName} hover:bg-gray-100`}>
                      <Avatar name={name} size={36} />
                      <span className={memberTextClassName}>
                        <span className="font-semibold">
                          {name}
                          {isMe && <span className="text-sm/[1.3] text-gray-500"> (you)</span>}
                        </span>
                        <span className="text-sm/[1.3] text-gray-500">
                          {ROLE_LABELS[u.role]}
                          {u.email && name !== u.email && ` · ${u.email}`}
                        </span>
                      </span>
                      {u.expiresAt && (
                        <span className="flex flex-wrap justify-end gap-1.5">
                          {u.expired ? (
                            <Chip tone="highlight">Expired</Chip>
                          ) : (
                            <Chip title="When this account stops holding capabilities">
                              Expires {formatDate(u.expiresAt)}
                            </Chip>
                          )}
                        </span>
                      )}
                    </MemberLink>
                  </li>
                )
              })}
            </ul>
            {isFetchingNextPage && <MembersSkeleton rows={3} />}
            {isFetchNextPageError && (
              <ErrorMessage error={usersQuery.error}>
                {' '}
                <Button variant="link" onClick={() => void fetchNextPage()}>
                  Try again
                </Button>
              </ErrorMessage>
            )}
            <div ref={listEndRef} aria-hidden="true" />
          </>
        )}
      </Card>
    </Page>
  )
}

const SKELETON_WIDTHS = ['9rem', '7rem', '10rem', '8rem']

function MembersSkeleton({ rows = 4 }: { rows?: number }) {
  return (
    <SkeletonGroup label="Loading members">
      <ul className={memberListClassName}>
        {Array.from({ length: rows }, (_, i) => (
          <li key={i}>
            <span className={memberRowClassName}>
              <Skeleton circle width={36} height={36} />
              <span className={memberTextClassName}>
                <SkeletonLine width={SKELETON_WIDTHS[i % SKELETON_WIDTHS.length]} height="0.875rem" />
                <SkeletonLine width="11rem" height="0.75rem" className="text-sm/[1.3]" />
              </span>
            </span>
          </li>
        ))}
      </ul>
    </SkeletonGroup>
  )
}

import { useInfiniteQuery } from '@tanstack/react-query'
import { useEffect, useMemo, useRef, useState } from 'react'
import { Link } from 'react-router'
import { errorMessage, listUsers, listUsersInfiniteQueryKey } from '../api/client'
import { useAuth } from '../auth'
import { Avatar } from '../Avatar'
import { SearchIcon, XIcon } from '../icons'
import { memberDisplayName } from '../names'
import { ROLE_LABELS } from '../roles'
import { SkeletonGroup, Skeleton, SkeletonLine, Spinner } from '../Skeleton'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { Chip } from '../ui/Chip'
import { Input } from '../ui/FormControls'
import { Page } from '../ui/Page'

const PAGE_SIZE = 20

const SEARCH_DELAY_MS = 250

const memberListClassName = 'border-t border-line'
const memberRowClassName = 'flex items-center gap-3 border-b border-line px-2 py-3 text-inherit no-underline'
const memberTextClassName = 'flex min-w-0 flex-1 flex-col leading-[1.3]'
const searchEndClassName = 'absolute top-1/2 right-1.5 grid size-7 -translate-y-1/2 place-items-center text-muted'

export function Members() {
  const { state } = useAuth()
  const [search, setSearch] = useState('')
  const debouncedSearch = useDebounced(search.trim(), SEARCH_DELAY_MS)

  const query = { q: debouncedSearch || undefined, limit: PAGE_SIZE }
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
  const sentinel = useRef<HTMLDivElement>(null)
  useEffect(() => {
    const el = sentinel.current
    if (!el || !hasNextPage || isFetchNextPageError) return
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting && !isFetchingNextPage) void fetchNextPage()
      },
      { rootMargin: '400px 0px' },
    )
    observer.observe(el)
    return () => observer.disconnect()
  }, [hasNextPage, isFetchingNextPage, isFetchNextPageError, fetchNextPage])

  if (state.status !== 'signed-in') return null

  return (
    <Page>
      <Card>
        <h1>Members</h1>
        <div className="relative">
          <SearchIcon className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-muted" />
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
                className={`${searchEndClassName} hover:bg-surface-hover hover:text-ink focus-visible:outline-offset-0`}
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
        {usersQuery.isPending ? (
          <MembersSkeleton />
        ) : usersQuery.isError && !usersQuery.data ? (
          <p className="text-sm text-danger">{errorMessage(usersQuery.error)}</p>
        ) : members.length === 0 ? (
          <p className="text-muted">{debouncedSearch ? `No members match “${debouncedSearch}”.` : 'No members yet.'}</p>
        ) : (
          <>
            <ul
              className={`${memberListClassName} animate-fade-in transition-opacity duration-120 data-stale:opacity-60 motion-reduce:animate-none`}
              aria-busy={usersQuery.isPlaceholderData}
              data-stale={usersQuery.isPlaceholderData || undefined}
            >
              {members.map((u) => {
                const name = memberDisplayName(u)
                return (
                  <li key={u.id}>
                    <Link
                      to={u.id === state.user.id ? '/profile' : `/profile/${u.id}`}
                      className={`${memberRowClassName} hover:bg-surface-hover`}
                    >
                      <Avatar name={name} size={36} />
                      <span className={memberTextClassName}>
                        <span className="font-semibold">
                          {name}
                          {u.id === state.user.id && <span className="text-sm/[1.3] text-muted"> (you)</span>}
                        </span>
                        <span className="text-sm/[1.3] text-muted">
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
                              Expires {new Date(u.expiresAt).toLocaleDateString()}
                            </Chip>
                          )}
                        </span>
                      )}
                    </Link>
                  </li>
                )
              })}
            </ul>
            {isFetchingNextPage && <MembersSkeleton rows={3} />}
            {isFetchNextPageError && (
              <p className="text-sm text-danger">
                {errorMessage(usersQuery.error)}{' '}
                <Button variant="link" onClick={() => void fetchNextPage()}>
                  Try again
                </Button>
              </p>
            )}
            <div ref={sentinel} aria-hidden="true" />
          </>
        )}
      </Card>
    </Page>
  )
}

function useDebounced(value: string, delay: number): string {
  const [settled, setSettled] = useState(value)
  useEffect(() => {
    const id = setTimeout(() => setSettled(value), value ? delay : 0)
    return () => clearTimeout(id)
  }, [value, delay])
  return value ? settled : ''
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
                <SkeletonLine
                  width={SKELETON_WIDTHS[i % SKELETON_WIDTHS.length]}
                  height="0.875rem"
                  className="h-[1.3em]"
                />
                <SkeletonLine width="11rem" height="0.75rem" className="h-[1.3em] text-sm" />
              </span>
            </span>
          </li>
        ))}
      </ul>
    </SkeletonGroup>
  )
}

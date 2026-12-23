import { useInfiniteQuery } from '@tanstack/react-query'
import { useEffect, useMemo, useRef, useState } from 'react'
import { Link } from 'react-router'
import { errorMessage, listUsers, listUsersInfiniteQueryKey } from '../api/client'
import { useAuth } from '../auth'
import { Avatar } from '../Avatar'
import { SearchIcon, XIcon } from '../icons'
import { memberDisplayName } from '../names'
import { ROLE_LABELS } from '../roles'
import { SkeletonGroup, Skeleton, Spinner } from '../Skeleton'

const PAGE_SIZE = 20

const SEARCH_DELAY_MS = 250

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
    <main className="page stack">
      <section className="card stack">
        <h1>Members</h1>
        <div className="member-search">
          <SearchIcon className="member-search-icon" />
          <input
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
            <span className="member-search-end" role="status" aria-label="Searching">
              <Spinner />
            </span>
          ) : (
            search && (
              <button
                type="button"
                className="member-search-end member-search-clear"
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
          <p className="error">{errorMessage(usersQuery.error)}</p>
        ) : members.length === 0 ? (
          <p className="muted">{debouncedSearch ? `No members match “${debouncedSearch}”.` : 'No members yet.'}</p>
        ) : (
          <>
            <ul className="member-list fade-in" aria-busy={usersQuery.isPlaceholderData} data-stale={usersQuery.isPlaceholderData || undefined}>
              {members.map((u) => {
                const name = memberDisplayName(u)
                return (
                  <li key={u.id}>
                    <Link to={u.id === state.user.id ? '/profile' : `/profile/${u.id}`} className="member">
                      <Avatar name={name} size={36} />
                      <span className="member-text">
                        <span className="member-name">
                          {name}
                          {u.id === state.user.id && <span className="muted small"> (you)</span>}
                        </span>
                        <span className="muted small">
                          {ROLE_LABELS[u.role]}
                          {u.email && name !== u.email && ` · ${u.email}`}
                        </span>
                      </span>
                      {u.expiresAt && (
                        <span className="chips">
                          {u.expired ? (
                            <span className="chip chip-warn">Expired</span>
                          ) : (
                            <span className="chip" title="When this account stops holding capabilities">
                              Expires {new Date(u.expiresAt).toLocaleDateString()}
                            </span>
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
              <p className="error">
                {errorMessage(usersQuery.error)}{' '}
                <button type="button" className="link" onClick={() => void fetchNextPage()}>
                  Try again
                </button>
              </p>
            )}
            <div ref={sentinel} aria-hidden="true" />
          </>
        )}
      </section>
    </main>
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
      <ul className="member-list">
        {Array.from({ length: rows }, (_, i) => (
          <li key={i}>
            <span className="member">
              <Skeleton circle width={36} height={36} />
              <span className="member-text">
                <span className="skeleton-line" style={{ height: '1.3em' }}>
                  <Skeleton width={SKELETON_WIDTHS[i % SKELETON_WIDTHS.length]} height="0.875rem" />
                </span>
                <span className="skeleton-line small" style={{ height: '1.3em' }}>
                  <Skeleton width="11rem" height="0.75rem" />
                </span>
              </span>
            </span>
          </li>
        ))}
      </ul>
    </SkeletonGroup>
  )
}

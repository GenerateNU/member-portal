import { useInfiniteQuery } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import { Link } from 'react-router'
import {
  errorMessage,
  listCapabilityHistory,
  listCapabilityHistoryInfiniteQueryKey,
  type CapabilityGrantEvent,
} from './api/client'
import { useAuth } from './auth'
import { humanizeName } from './capabilities'
import { Skeleton } from './Skeleton'

const PAGE_SIZE = 50

export function CapabilityHistory({ userId }: { userId: number }) {
  const [open, setOpen] = useState(false)
  const history = useInfiniteQuery({
    queryKey: listCapabilityHistoryInfiniteQueryKey({ path: { userId }, query: { limit: PAGE_SIZE } }),
    queryFn: ({ pageParam, signal }) => fetchCapabilityHistoryPage(userId, pageParam, signal),
    initialPageParam: undefined as number | undefined,
    getNextPageParam: (last) => last.nextBefore,
    enabled: open,
  })

  const changes = useMemo(
    () => changesFromEvents((history.data?.pages ?? []).flatMap((p) => p.events)),
    [history.data],
  )

  return (
    <details className="history" onToggle={(e) => setOpen(e.currentTarget.open)}>
      <summary>History</summary>
      <div className="history-body">
        {history.isPending && <Skeleton height="2.5rem" />}
        {history.isError && (
          <p className="error" role="alert">
            {errorMessage(history.error)}
          </p>
        )}
        {history.isSuccess && <ChangeList changes={changes} />}
        {history.hasNextPage && (
          <button
            type="button"
            className="secondary compact"
            aria-busy={history.isFetchingNextPage || undefined}
            disabled={history.isFetchingNextPage}
            onClick={() => void history.fetchNextPage()}
          >
            Show older
          </button>
        )}
      </div>
    </details>
  )
}

function ChangeList({ changes }: { changes: Change[] }) {
  if (changes.length === 0) {
    return <p className="muted small">No capabilities have been granted or revoked yet.</p>
  }
  return (
    <ol className="history-list">
      {changes.map((change) => (
        <ChangeItem key={change.events.at(-1)!.id} change={change} />
      ))}
    </ol>
  )
}

function ChangeItem({ change }: { change: Change }) {
  return (
    <li className="history-change">
      <ul className="history-events">
        {change.events.map((event) => (
          <GrantEventItem key={event.id} event={event} />
        ))}
      </ul>
      <p className="muted small">
        by <ActorName actor={change.actor} /> ·{' '}
        <time dateTime={change.occurredAt}>{formatDateTime(change.occurredAt)}</time>
      </p>
    </li>
  )
}

function GrantEventItem({ event }: { event: CapabilityGrantEvent }) {
  return (
    <li>
      <span className="history-action" data-action={event.action}>
        {event.action === 'granted' ? 'Granted' : 'Revoked'}
      </span>{' '}
      {humanizeName(event.capability)}
      {event.modifier && <> › {humanizeName(event.modifier)}</>}
    </li>
  )
}

function formatDateTime(timestamp: string) {
  return new Date(timestamp).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
}

async function fetchCapabilityHistoryPage(userId: number, before: number | undefined, signal: AbortSignal) {
  const { data } = await listCapabilityHistory({
    path: { userId },
    query: { limit: PAGE_SIZE, before },
    signal,
    throwOnError: true,
  })
  return data
}

type Actor = CapabilityGrantEvent['actor']

type Change = { actor: Actor; occurredAt: string; events: CapabilityGrantEvent[] }

function changesFromEvents(events: CapabilityGrantEvent[]): Change[] {
  const changes: Change[] = []
  for (const e of events) {
    const last = changes.at(-1)
    if (last && last.occurredAt === e.occurredAt && sameActor(last.actor, e.actor)) last.events.unshift(e)
    else changes.push({ actor: e.actor, occurredAt: e.occurredAt, events: [e] })
  }
  return changes
}

function sameActor(a: Actor, b: Actor) {
  if (a.kind === 'system' || b.kind === 'system') return a.kind === b.kind
  return a.id === b.id
}

function ActorName({ actor }: { actor: Actor }) {
  const { state } = useAuth()
  if (actor.kind === 'system') return <span className="history-system">System</span>
  if (actor.id === undefined) return <>a deleted member</>
  const isMe = state.status === 'signed-in' && state.user.id === actor.id
  return <Link to={isMe ? '/profile' : `/profile/${actor.id}`}>{isMe ? 'you' : actor.name}</Link>
}

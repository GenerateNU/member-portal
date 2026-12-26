import { useInfiniteQuery } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import { Link } from 'react-router'
import { twMerge } from 'tailwind-merge'
import {
  errorMessage,
  listCapabilityHistory,
  listCapabilityHistoryInfiniteQueryKey,
  type CapabilityGrantEvent,
} from './api/client'
import { useAuth } from './useAuth'
import { humanizeName } from './capabilities'
import { Skeleton } from './Skeleton'
import { Button } from './ui/Button'
import { Chip } from './ui/Chip'
import { textLinkClassName } from './ui/sharedClassNames'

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
    <details className="group/history" onToggle={(e) => setOpen(e.currentTarget.open)}>
      <summary className="w-fit cursor-pointer font-mono text-sm font-bold text-gray-500 group-open/history:text-ink hover:text-ink">
        History
      </summary>
      <div className="flex flex-col gap-3 pt-3">
        {history.isPending && <Skeleton height="2.5rem" />}
        {history.isError && (
          <p className="text-sm text-red-700" role="alert">
            {errorMessage(history.error)}
          </p>
        )}
        {history.isSuccess && <ChangeList changes={changes} />}
        {history.hasNextPage && (
          <Button
            className="self-start"
            variant="secondary"
            size="small"
            busy={history.isFetchingNextPage}
            onClick={() => void history.fetchNextPage()}
          >
            Show older
          </Button>
        )}
      </div>
    </details>
  )
}

function ChangeList({ changes }: { changes: Change[] }) {
  if (changes.length === 0) {
    return <p className="text-sm text-gray-500">No capabilities have been granted or revoked yet.</p>
  }
  return (
    <ol className="border-t border-gray-200">
      {changes.map((change) => (
        <ChangeItem key={change.events.at(-1)!.id} change={change} />
      ))}
    </ol>
  )
}

function ChangeItem({ change }: { change: Change }) {
  return (
    <li className="flex flex-col gap-1 border-b border-gray-200 py-2.5">
      <ul>
        {change.events.map((event) => (
          <GrantEventItem key={event.id} event={event} />
        ))}
      </ul>
      <p className="text-sm text-gray-500">
        by <ActorName actor={change.actor} /> ·{' '}
        <time dateTime={change.occurredAt}>{formatDateTime(change.occurredAt)}</time>
      </p>
    </li>
  )
}

function GrantEventItem({ event }: { event: CapabilityGrantEvent }) {
  return (
    <li>
      <span
        className={twMerge(
          'font-mono text-xs leading-none font-bold tracking-wider uppercase',
          event.action === 'granted' ? 'text-blue' : 'text-red-700',
        )}
      >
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
  if (actor.kind === 'system') {
    return (
      <Chip tone="highlight" className="inline px-1.5 py-0.5">
        System
      </Chip>
    )
  }
  if (actor.id === undefined) return <>a deleted member</>
  const isMe = state.status === 'signed-in' && state.user.id === actor.id
  return (
    <Link to={isMe ? '/profile' : `/profile/${actor.id}`} className={textLinkClassName}>
      {isMe ? 'you' : actor.name}
    </Link>
  )
}

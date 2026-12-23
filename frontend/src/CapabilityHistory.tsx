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
import { useAuth } from './auth'
import { humanizeName } from './capabilities'
import { Skeleton } from './Skeleton'
import { Button } from './ui/Button'
import { Chip } from './ui/Chip'

const PAGE_SIZE = 50

export function CapabilityHistory({ userId }: { userId: number }) {
  const [open, setOpen] = useState(false)
  const history = useInfiniteQuery({
    queryKey: listCapabilityHistoryInfiniteQueryKey({ path: { userId }, query: { limit: PAGE_SIZE } }),
    queryFn: async ({ pageParam, signal }) =>
      (
        await listCapabilityHistory({
          path: { userId },
          query: { limit: PAGE_SIZE, before: pageParam },
          signal,
          throwOnError: true,
        })
      ).data,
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
      <summary className="w-fit cursor-pointer font-mono text-sm font-bold text-muted group-open/history:text-ink hover:text-ink">
        History
      </summary>
      <div className="flex flex-col items-start gap-3 pt-3 [&>:not(button)]:self-stretch">
        {history.isPending ? (
          <Skeleton height="2.5rem" />
        ) : history.isError ? (
          <p className="text-sm text-danger" role="alert">
            {errorMessage(history.error)}
          </p>
        ) : changes.length === 0 ? (
          <p className="text-sm text-muted">No capabilities have been granted or revoked yet.</p>
        ) : (
          <ol className="border-t border-line">
            {changes.map((change) => (
              <li key={change.events.at(-1)!.id} className="flex flex-col gap-1 border-b border-line py-2.5">
                <ul>
                  {change.events.map((e) => (
                    <li key={e.id}>
                      <span
                        className={twMerge(
                          'font-mono text-xs leading-none font-bold tracking-[0.06em] uppercase',
                          e.action === 'granted' ? 'text-blue' : 'text-danger',
                        )}
                      >
                        {e.action === 'granted' ? 'Granted' : 'Revoked'}
                      </span>{' '}
                      {humanizeName(e.capability)}
                      {e.modifier && <> › {humanizeName(e.modifier)}</>}
                    </li>
                  ))}
                </ul>
                <p className="text-sm text-muted">
                  by <ActorName actor={change.actor} /> ·{' '}
                  <time dateTime={change.occurredAt}>
                    {new Date(change.occurredAt).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })}
                  </time>
                </p>
              </li>
            ))}
          </ol>
        )}
        {history.hasNextPage && (
          <Button variant="secondary" size="small" busy={history.isFetchingNextPage} onClick={() => void history.fetchNextPage()}>
            Show older
          </Button>
        )}
      </div>
    </details>
  )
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
  return <Link to={isMe ? '/profile' : `/profile/${actor.id}`}>{isMe ? 'you' : actor.name}</Link>
}

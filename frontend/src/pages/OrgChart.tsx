import { useQuery } from '@tanstack/react-query'
import { useMemo, useRef, useState } from 'react'
import { listUsers, listUsersQueryKey, type User } from '../api/client'
import { useBranches } from '../branches'
import { buildOrgChart, type OrgChartNode } from '../orgchart/buildOrgChart'
import { CARD_WIDTH, layoutOrgChart } from '../orgchart/layoutOrgChart'
import { OrgChartCard } from '../orgchart/OrgChartCard'
import { Spinner } from '../Skeleton'
import { Card } from '../ui/Card'
import { ErrorMessage } from '../ui/ErrorMessage'
import { PageHeading } from '../ui/Heading'
import { Page } from '../ui/Page'
import { PanZoom, type PanZoomHandle } from '../ui/PanZoom'
import { useAuth } from '../useAuth'

const EVERYONE_QUERY = { activeOnly: true, limit: 100 }

async function fetchEveryone(signal: AbortSignal) {
  // By id, since someone can appear on two pages if a member joins between requests.
  const users = new Map<string, User>()
  let offset: number | undefined = 0
  while (offset !== undefined) {
    const { data }: Awaited<ReturnType<typeof listUsers<true>>> = await listUsers({
      query: { ...EVERYONE_QUERY, offset },
      signal,
      throwOnError: true,
    })
    for (const u of data.users) users.set(u.id, u)
    offset = data.nextOffset
  }
  return [...users.values()]
}

export function OrgChart() {
  const { state } = useAuth()
  const branches = useBranches()
  const everyone = useQuery({
    // Starts like the members list's key, so that editing a member refreshes this too.
    queryKey: [...listUsersQueryKey({ query: EVERYONE_QUERY }), 'every page'],
    queryFn: ({ signal }) => fetchEveryone(signal),
  })
  const root = useMemo(
    () => everyone.data && branches.data && buildOrgChart(everyone.data, branches.data),
    [everyone.data, branches.data],
  )

  if (state.status !== 'signed-in') return null

  return (
    // On small screens the sidebar is a bar above the page, 4.3125rem tall.
    <Page className="h-[calc(100dvh-4.3125rem)] min-h-100 max-w-none md:h-dvh">
      <Card className="min-h-0 flex-1 gap-0 p-0">
        <div className="border-b border-ink px-6 py-4">
          <PageHeading>Org Chart</PageHeading>
          <p className="text-sm text-muted">Drag to move around, and scroll or pinch to zoom.</p>
        </div>
        {root ? (
          <Chart root={root} myId={state.user.id} />
        ) : everyone.isError || branches.isError ? (
          <div className="p-6">
            <ErrorMessage error={everyone.error ?? branches.error} />
          </div>
        ) : (
          <div className="grid flex-1 place-items-center" role="status" aria-label="Loading the org chart">
            <Spinner size={32} />
          </div>
        )}
      </Card>
    </Page>
  )
}

function Chart({ root, myId }: { root: OrgChartNode; myId: string }) {
  const [collapsedIds, setCollapsedIds] = useState<ReadonlySet<string>>(
    () => new Set(root.children.map((branch) => branch.id)),
  )
  const panZoomRef = useRef<PanZoomHandle>(null)
  const layout = useMemo(() => layoutOrgChart(root, collapsedIds), [root, collapsedIds])

  function toggle(node: OrgChartNode) {
    const opening = collapsedIds.has(node.id)
    const next = new Set(collapsedIds)
    if (opening) expandAll(node, next)
    else next.add(node.id)
    setCollapsedIds(next)

    const nextCards = layoutOrgChart(root, next).cards
    if (opening) {
      const opened = nextCards.filter((card) => contains(node, card.node))
      const x = Math.min(...opened.map((card) => card.x))
      const y = Math.min(...opened.map((card) => card.y))
      const right = Math.max(...opened.map((card) => card.x + CARD_WIDTH))
      const bottom = Math.max(...opened.map((card) => card.y + card.height))
      panZoomRef.current?.fitArea({ x, y, width: right - x, height: bottom - y })
      return
    }
    // The chart gets narrower: move the view along, so that the card stays under the cursor.
    const before = layout.cards.find((card) => card.node === node)!
    const after = nextCards.find((card) => card.node === node)!
    panZoomRef.current?.panBy({ x: before.x - after.x, y: before.y - after.y })
  }

  return (
    <PanZoom
      ref={panZoomRef}
      label="Org chart"
      width={layout.width}
      height={layout.height}
      className="flex-1 bg-[radial-gradient(var(--color-gray-300)_1px,transparent_1px)] bg-size-[20px_20px]"
    >
      <svg
        className="absolute inset-0 overflow-visible"
        width={layout.width}
        height={layout.height}
        fill="none"
        strokeWidth={4}
        aria-hidden="true"
      >
        {layout.lines.map(({ id, path, color }) => (
          <path
            key={id}
            d={path}
            stroke={color}
            className="transition-[d,opacity] duration-200 ease-out starting:opacity-0"
          />
        ))}
      </svg>
      {layout.cards.map((card) => (
        <OrgChartCard
          key={card.node.id}
          card={card}
          myId={myId}
          onToggle={card.collapsible ? () => toggle(card.node) : undefined}
        />
      ))}
    </PanZoom>
  )
}

/** Opens a node and everything below it, so that opening a branch shows all of it. */
function expandAll(node: OrgChartNode, collapsedIds: Set<string>) {
  collapsedIds.delete(node.id)
  for (const child of node.children) expandAll(child, collapsedIds)
}

function contains(node: OrgChartNode, other: OrgChartNode): boolean {
  return node === other || node.children.some((child) => contains(child, other))
}

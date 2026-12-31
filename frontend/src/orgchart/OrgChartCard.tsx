import { ChevronDownIcon } from 'lucide-react'
import { Avatar } from '../Avatar'
import { MemberLink } from '../MemberLink'
import { memberDisplayName } from '../names'
import { ROLE_LABELS } from '../roles'
import { fadeInClassName } from '../ui/sharedClassNames'
import { countPeopleBelow } from './buildOrgChart'
import { CARD_HEADER_HEIGHT, CARD_ROW_HEIGHT, CARD_TOGGLE_HEIGHT, CARD_WIDTH, type PlacedCard } from './layoutOrgChart'

const rowClassName = 'flex items-center gap-2.5 px-3 text-sm'

export function OrgChartCard({
  card: { node, x, y, height, expanded },
  myId,
  onToggle,
}: {
  card: PlacedCard
  myId: string
  /** Absent when the card can't be collapsed. */
  onToggle?: () => void
}) {
  const { title, subtitle, color, people, emptyText, showRoles } = node
  const below = countPeopleBelow(node)

  return (
    <section
      aria-label={`${title}, ${subtitle}`}
      className="absolute top-0 left-0 border border-ink bg-white transition-[translate] duration-200 ease-out"
      style={{ width: CARD_WIDTH, height, translate: `${x}px ${y}px` }}
    >
      <div className={fadeInClassName}>
        <header
          className="flex flex-col justify-center border-t-6 border-ink px-3 leading-tight"
          style={{ height: CARD_HEADER_HEIGHT, borderColor: color }}
        >
          <h2 className="truncate font-mono text-[0.9375rem] font-bold" title={title}>
            {title}
          </h2>
          <p className="truncate text-sm/tight text-gray-500">{subtitle}</p>
        </header>
        {people.length > 0 ? (
          <ul>
            {people.map((u) => {
              const name = memberDisplayName(u)
              const isMe = u.id === myId
              return (
                <li key={u.id}>
                  <MemberLink
                    userId={u.id}
                    isMe={isMe}
                    state={{ openedFromPath: '/org-chart' }}
                    className={`${rowClassName} border-t border-gray-200 hover:bg-gray-100 focus-visible:-outline-offset-2`}
                    style={{ height: CARD_ROW_HEIGHT }}
                  >
                    <Avatar name={name} size={28} />
                    <span className="flex min-w-0 flex-col leading-tight">
                      <span className="truncate font-semibold" title={name}>
                        {name}
                        {isMe && <span className="font-normal text-gray-500"> (you)</span>}
                      </span>
                      {showRoles && <span className="text-xs/tight text-gray-500">{ROLE_LABELS[u.role]}</span>}
                    </span>
                  </MemberLink>
                </li>
              )
            })}
          </ul>
        ) : (
          emptyText && (
            <p className={`${rowClassName} border-t border-gray-200 text-muted`} style={{ height: CARD_ROW_HEIGHT }}>
              {emptyText}
            </p>
          )
        )}
        {onToggle && (
          <button
            type="button"
            aria-expanded={expanded}
            className="flex w-full items-center justify-between border-t border-ink px-3 font-mono text-xs font-bold hover:bg-gray-100 focus-visible:-outline-offset-2"
            style={{ height: CARD_TOGGLE_HEIGHT }}
            onClick={onToggle}
          >
            {expanded ? 'Hide' : 'Show'} {below} {below === 1 ? 'person' : 'people'}
            <ChevronDownIcon
              size={16}
              className={`transition-[rotate] duration-200 ${expanded ? 'rotate-180' : ''}`}
              aria-hidden="true"
            />
          </button>
        )}
      </div>
    </section>
  )
}

import { useState } from 'react'
import { Link } from 'react-router'
import { twMerge } from 'tailwind-merge'
import { useAuth } from '../useAuth'
import { ArrowRightIcon, CloudSunIcon, ExternalIcon, MoonIcon, PencilIcon, PlusIcon, SunIcon } from '../icons'
import { canRequestFunds } from '../capabilities'
import { buttonClassName } from '../ui/buttonClassName'
import { Card } from '../ui/Card'
import { SectionHeading } from '../ui/Heading'
import { darkDotGridClassName } from '../ui/sharedClassNames'

const quickActionClassName = twMerge(
  buttonClassName({ variant: 'secondary' }),
  'justify-start px-3 py-1.5 text-sm whitespace-nowrap',
)
const bigActionClassName = buttonClassName({ size: 'large' })

export function Home() {
  const { state } = useAuth()
  const [{ greeting, Icon }] = useState(() => timeOfDay(new Date().getHours()))
  if (state.status !== 'signed-in') return null
  const { user, config } = state
  const profile = user.profile
  const firstName = user.preferredName || profile?.full_name?.split(' ')[0] || user.email.split('@')[0]

  return (
    <main className="mx-auto flex max-w-5xl flex-col gap-4 p-6">
      <div className="grid grid-cols-1 gap-4 md:grid-cols-2 min-[1100px]:grid-cols-[45%_1fr_1fr]">
        <Card
          className={`min-h-48 justify-end gap-2 uppercase md:col-span-2 min-[1100px]:col-span-1 ${darkDotGridClassName}`}
        >
          <p className="ml-1 inline-flex items-center gap-2 font-mono text-sm leading-none text-yellow">
            <Icon width={16} height={16} />
            Hey {firstName},
          </p>
          <p className="font-mono text-[clamp(2.5rem,5vw,3.75rem)] leading-none font-bold tracking-[-0.03em]">
            {greeting}
          </p>
        </Card>

        <Card>
          <SectionHeading>Quick actions</SectionHeading>
          <div className="flex flex-col gap-2">
            {canRequestFunds(user) && (
              <>
                <Link to="/requests/new/order" className={quickActionClassName}>
                  <PlusIcon width={16} height={16} />
                  Request an order
                </Link>
                <Link to="/requests/new/reimbursement" className={quickActionClassName}>
                  <PlusIcon width={16} height={16} />
                  Request a reimbursement
                </Link>
              </>
            )}
            <Link to="/profile" className={quickActionClassName}>
              <PencilIcon width={16} height={16} />
              Set preferred name
            </Link>
            <a href={config.portalUrl} className={quickActionClassName}>
              <ExternalIcon width={16} height={16} />
              {profile ? 'Edit portal profile' : 'Finish portal profile'}
            </a>
          </div>
        </Card>

        <div className="flex flex-col gap-2">
          {canRequestFunds(user) && (
            <Link to="/requests" className={bigActionClassName}>
              My requests
              <ArrowRightIcon />
            </Link>
          )}
          <Link to="/profile" className={bigActionClassName}>
            View profile
            <ArrowRightIcon />
          </Link>
          <a href={config.portalUrl} className={bigActionClassName}>
            Open the portal
            <ArrowRightIcon />
          </a>
        </div>
      </div>
    </main>
  )
}

function timeOfDay(hour: number) {
  if (hour < 5) return { greeting: 'Burning the midnight oil?', Icon: MoonIcon }
  if (hour < 12) return { greeting: 'Good morning!', Icon: SunIcon }
  if (hour < 18) return { greeting: 'Good afternoon!', Icon: CloudSunIcon }
  return { greeting: 'Good evening!', Icon: MoonIcon }
}

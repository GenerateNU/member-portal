import { useState } from 'react'
import { Link } from 'react-router'
import { useAuth } from '../auth'
import { ArrowRightIcon, CloudSunIcon, ExternalIcon, MoonIcon, PencilIcon, SunIcon } from '../icons'

export function Home() {
  const { state } = useAuth()
  const [{ greeting, Icon }] = useState(() => timeOfDay(new Date().getHours()))
  if (state.status !== 'signed-in') return null
  const { user, config } = state
  const profile = user.profile
  const firstName = user.preferredName || profile?.full_name?.split(' ')[0] || user.email.split('@')[0]

  return (
    <main className="dashboard">
      <div className="dash-row">
        <section className="card greeting">
          <p className="greeting-hey">
            <Icon width={16} height={16} />
            Hey {firstName},
          </p>
          <p className="greeting-big">{greeting}</p>
        </section>

        <section className="card">
          <h2>Quick actions</h2>
          <div className="actions">
            <Link to="/profile" className="button secondary">
              <PencilIcon width={16} height={16} />
              Set preferred name
            </Link>
            <a href={config.portalUrl} className="button secondary">
              <ExternalIcon width={16} height={16} />
              {profile ? 'Edit portal profile' : 'Finish portal profile'}
            </a>
          </div>
        </section>

        <div className="actions">
          <Link to="/profile" className="button big">
            View profile
            <ArrowRightIcon />
          </Link>
          <a href={config.portalUrl} className="button big">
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

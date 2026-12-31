import {
  ChevronUpIcon,
  HouseIcon,
  LandmarkIcon,
  LogOutIcon,
  NetworkIcon,
  ReceiptIcon,
  UserIcon,
  UsersIcon,
} from 'lucide-react'
import { useId, useState } from 'react'
import { Link, NavLink } from 'react-router'
import { twMerge } from 'tailwind-merge'
import { useAuth } from './useAuth'
import { Avatar } from './Avatar'
import { Brand } from './Brand'
import { currentUserDisplayName } from './names'
import { canRequestFunds, canViewFinance } from './capabilities'
import { usePopover } from './hooks/usePopover'
import { Spinner } from './Skeleton'
import { Chip } from './ui/Chip'

const revealWhenExpanded =
  'max-md:sr-only whitespace-nowrap md:opacity-0 md:transition-opacity md:duration-200 md:group-hover/sidebar:opacity-100 md:group-has-focus-visible/sidebar:opacity-100 md:group-data-open/sidebar:opacity-100'

const navLinkClassName = ({ isActive }: { isActive: boolean }) =>
  twMerge(
    'flex h-10 items-center gap-3 px-2.5 font-mono text-sm leading-none text-ink transition-colors duration-120 hover:bg-gray-100 [&>svg]:flex-none',
    isActive && 'bg-gray-100 font-bold',
  )

const userMenuItemClassName =
  'flex w-full items-center gap-3 px-2.5 py-2 text-left text-[0.9375rem] font-medium text-ink disabled:opacity-50 not-disabled:hover:bg-gray-100'

export function Sidebar() {
  const { state, signOut } = useAuth()
  const { open: menuOpen, setOpen: setMenuOpen, rootRef, triggerRef } = usePopover()
  const [signingOut, setSigningOut] = useState(false)
  const menuId = useId()

  if (state.status !== 'signed-in') return null
  const { user, config, avatarUrl } = state
  const name = currentUserDisplayName(user)

  async function logOut() {
    setSigningOut(true)
    await signOut()
    setSigningOut(false)
  }

  return (
    <aside
      data-open={menuOpen || undefined}
      className="group/sidebar print:hidden sticky top-0 z-20 flex items-center gap-3 border-b border-ink bg-white px-4 py-2 md:fixed md:inset-y-0 md:left-0 md:w-18.25 md:flex-col md:items-stretch md:gap-6 md:overflow-hidden md:border-r md:border-b-0 md:p-4 md:transition-[width] md:duration-200 md:hover:w-64 md:has-focus-visible:w-64 md:data-open:w-64"
    >
      <Link to="/" className="block p-1" aria-label="Generate Member Portal, home">
        <Brand nameClassName={twMerge('hidden md:inline', revealWhenExpanded)} />
      </Link>

      <nav className="flex gap-1 md:flex-col" aria-label="Main">
        <NavLink to="/" end title="Home" className={navLinkClassName}>
          <HouseIcon />
          <span className={revealWhenExpanded}>Home</span>
        </NavLink>
        {canRequestFunds(user) && (
          <NavLink to="/requests" title="FinOps" className={navLinkClassName}>
            <ReceiptIcon />
            <span className={revealWhenExpanded}>FinOps</span>
          </NavLink>
        )}
        {canViewFinance(user) && (
          <NavLink to="/finance" title="Finance" className={navLinkClassName}>
            <LandmarkIcon />
            <span className={revealWhenExpanded}>Finance</span>
          </NavLink>
        )}
        {!user.expired && (
          <NavLink to="/members" title="Members" className={navLinkClassName}>
            <UsersIcon />
            <span className={revealWhenExpanded}>Members</span>
          </NavLink>
        )}
        {!user.expired && (
          <NavLink to="/org-chart" title="Org Chart" className={navLinkClassName}>
            <NetworkIcon />
            <span className={revealWhenExpanded}>Org Chart</span>
          </NavLink>
        )}
      </nav>

      <div className="relative ml-auto md:mt-auto md:ml-0" ref={rootRef}>
        <div
          id={menuId}
          data-open={menuOpen || undefined}
          inert={!menuOpen}
          className="invisible absolute top-[calc(100%+0.5rem)] right-0 z-1 flex w-56 origin-top-right -translate-y-2 scale-97 flex-col border border-ink bg-white p-1.5 opacity-0 transition-[opacity,translate,scale,visibility] duration-200 data-open:visible data-open:translate-y-0 data-open:scale-100 data-open:opacity-100 md:top-auto md:-right-1.5 md:bottom-[calc(100%+0.5rem)] md:-left-1.5 md:w-auto md:origin-bottom-left md:translate-y-2"
        >
          <div className="mb-1.5 flex min-w-0 flex-col items-start gap-0.5 border-b border-gray-200 px-2.5 pt-2 pb-3 leading-tight *:max-w-full">
            <span className="truncate font-semibold">{name}</span>
            <span className="truncate text-sm/tight text-gray-500">{user.email}</span>
            {config.testMode && (
              <Chip tone="highlight" className="mt-1.5 py-1" title="Sign-in is skipped. You are the built-in dev user.">
                Test mode
              </Chip>
            )}
          </div>
          <Link to="/profile" className={userMenuItemClassName} onClick={() => setMenuOpen(false)}>
            <UserIcon />
            Profile
          </Link>
          <button
            className={userMenuItemClassName}
            onClick={() => void logOut()}
            disabled={config.testMode || signingOut}
            title={
              config.testMode
                ? 'Test mode signs every request in as the dev user, so there is nothing to log out of.'
                : undefined
            }
          >
            {signingOut ? <Spinner size={20} /> : <LogOutIcon />}
            {signingOut ? 'Logging out…' : 'Log out'}
          </button>
        </div>

        <button
          ref={triggerRef}
          className="group/profile flex items-center gap-2.5 overflow-hidden rounded-full p-1.5 text-left text-ink hover:bg-gray-100 aria-expanded:bg-gray-100 md:-mx-1.5 md:w-[calc(100%+0.75rem)] md:rounded-none"
          aria-expanded={menuOpen}
          aria-controls={menuId}
          aria-label={`Account: ${name}`}
          onClick={() => setMenuOpen((open) => !open)}
        >
          <Avatar name={name} src={avatarUrl} />
          <span className={twMerge('hidden min-w-0 flex-1 flex-col leading-tight md:flex', revealWhenExpanded)}>
            <span className="truncate font-semibold">{name}</span>
            {name !== user.email && <span className="truncate text-sm/tight text-gray-500">{user.email}</span>}
          </span>
          <span className={twMerge('hidden pr-1 md:flex', revealWhenExpanded)}>
            <ChevronUpIcon
              size={16}
              className="rotate-180 transition-[rotate] duration-200 group-aria-expanded/profile:rotate-0"
            />
          </span>
        </button>
      </div>
    </aside>
  )
}

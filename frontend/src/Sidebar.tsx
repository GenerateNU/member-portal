import { useEffect, useId, useRef, useState } from 'react'
import { Link, NavLink } from 'react-router'
import { twMerge } from 'tailwind-merge'
import { useAuth } from './auth'
import { Avatar } from './Avatar'
import { Brand } from './Brand'
import { currentUserDisplayName } from './names'
import { canManageUsers } from './capabilities'
import { Spinner } from './Skeleton'
import { ChevronIcon, HomeIcon, LogOutIcon, UserIcon, UsersIcon } from './icons'
import { Chip } from './ui/Chip'

const revealWhenExpanded =
  'whitespace-nowrap md:opacity-0 md:transition-opacity md:duration-120 sidebar-expanded:opacity-100 sidebar-expanded:delay-80 sidebar-expanded:duration-180'

const navLinkClassName = ({ isActive }: { isActive: boolean }) =>
  twMerge(
    'flex h-10 items-center gap-3 px-2.5 font-mono text-sm leading-none text-ink no-underline transition-colors duration-120 hover:bg-surface-hover [&>svg]:flex-none',
    isActive && 'bg-surface-hover font-bold',
  )

const userMenuItemClassName =
  'flex w-full items-center gap-3 px-2.5 py-2 text-left text-[0.9375rem] font-medium text-ink no-underline disabled:opacity-50 not-disabled:hover:bg-surface-hover'

export function Sidebar() {
  const { state, signOut } = useAuth()
  const [menuOpen, setMenuOpen] = useState(false)
  const [signingOut, setSigningOut] = useState(false)
  const userRef = useRef<HTMLDivElement>(null)
  const buttonRef = useRef<HTMLButtonElement>(null)
  const menuId = useId()

  useEffect(() => {
    if (!menuOpen) return
    function onPointerDown(e: PointerEvent) {
      if (!userRef.current?.contains(e.target as Node)) setMenuOpen(false)
    }
    function onKeyDown(e: KeyboardEvent) {
      if (e.key !== 'Escape') return
      setMenuOpen(false)
      buttonRef.current?.focus()
    }
    document.addEventListener('pointerdown', onPointerDown)
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('pointerdown', onPointerDown)
      document.removeEventListener('keydown', onKeyDown)
    }
  }, [menuOpen])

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
      data-sidebar
      data-open={menuOpen || undefined}
      className="sticky top-0 z-20 flex items-center gap-4 border-b border-ink bg-white px-4 py-2 md:fixed md:inset-y-0 md:left-0 md:w-rail md:flex-col md:items-stretch md:gap-6 md:overflow-hidden md:border-r md:border-b-0 md:p-4 md:transition-[width] md:duration-240 md:ease-snappy md:hover:w-rail-open md:has-focus-visible:w-rail-open md:data-open:w-rail-open"
    >
      <Link to="/" className="block p-1 text-inherit no-underline" aria-label="Generate Member Portal, home">
        <Brand nameClassName={twMerge('hidden md:inline', revealWhenExpanded)} />
      </Link>

      <nav className="flex gap-1 md:flex-col" aria-label="Main">
        <NavLink to="/" end title="Home" className={navLinkClassName}>
          <HomeIcon />
          <span className={revealWhenExpanded}>Home</span>
        </NavLink>
        {canManageUsers(user) && (
          <NavLink to="/members" title="Members" className={navLinkClassName}>
            <UsersIcon />
            <span className={revealWhenExpanded}>Members</span>
          </NavLink>
        )}
      </nav>

      <div className="relative ml-auto md:mt-auto md:ml-0" ref={userRef}>
        <div
          id={menuId}
          data-open={menuOpen || undefined}
          inert={!menuOpen}
          className="invisible absolute top-[calc(100%+0.5rem)] right-0 z-1 flex w-56 origin-top-right -translate-y-2 scale-97 flex-col border border-ink bg-white p-1.5 opacity-0 transition-[opacity,translate,scale,visibility] duration-200 ease-snappy data-open:visible data-open:translate-y-0 data-open:scale-100 data-open:opacity-100 md:top-auto md:-right-1.5 md:bottom-[calc(100%+0.5rem)] md:-left-1.5 md:w-auto md:origin-bottom-left md:translate-y-2"
        >
          <div className="mb-1.5 flex min-w-0 flex-col items-start gap-0.5 border-b border-line px-2.5 pt-2 pb-3 leading-tight *:max-w-full">
            <span className="truncate font-semibold">{name}</span>
            <span className="truncate text-sm/tight text-muted">{user.email}</span>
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
          ref={buttonRef}
          className="group/profile flex items-center gap-2.5 overflow-hidden rounded-full p-1.5 text-left text-ink hover:bg-surface-hover aria-expanded:bg-surface-hover md:-mx-1.5 md:w-[calc(100%+0.75rem)] md:rounded-none"
          aria-expanded={menuOpen}
          aria-controls={menuId}
          aria-label={`Account: ${name}`}
          onClick={() => setMenuOpen((open) => !open)}
        >
          <Avatar name={name} src={avatarUrl} />
          <span className={twMerge('hidden min-w-0 flex-1 flex-col leading-tight md:flex', revealWhenExpanded)}>
            <span className="truncate font-semibold">{name}</span>
            {name !== user.email && <span className="truncate text-sm/tight text-muted">{user.email}</span>}
          </span>
          <span className={twMerge('hidden pr-1 md:flex', revealWhenExpanded)}>
            <ChevronIcon className="rotate-180 transition-[rotate] duration-200 ease-snappy group-aria-expanded/profile:rotate-0" />
          </span>
        </button>
      </div>
    </aside>
  )
}

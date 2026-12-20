import { useEffect, useId, useRef, useState } from 'react'
import { Link, NavLink } from 'react-router'
import { useAuth } from './auth'
import { Avatar } from './Avatar'
import { Brand } from './Brand'
import { currentUserDisplayName } from './names'
import { canManageUsers } from './capabilities'
import { Spinner } from './Skeleton'
import { ChevronIcon, HomeIcon, LogOutIcon, UserIcon, UsersIcon } from './icons'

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
    <aside className="sidebar" data-open={menuOpen || undefined}>
      <Link to="/" className="sidebar-brand" aria-label="Generate Member Portal, home">
        <Brand />
      </Link>

      <nav className="sidebar-nav" aria-label="Main">
        <NavLink to="/" end title="Home">
          <HomeIcon />
          <span className="sidebar-label">Home</span>
        </NavLink>
        {canManageUsers(user) && (
          <NavLink to="/members" title="Members">
            <UsersIcon />
            <span className="sidebar-label">Members</span>
          </NavLink>
        )}
      </nav>

      <div className="sidebar-user" ref={userRef}>
        <div className="user-menu" id={menuId} data-open={menuOpen || undefined} inert={!menuOpen}>
          <div className="user-menu-head">
            <span className="sidebar-name">{name}</span>
            <span className="muted small sidebar-email">{user.email}</span>
            {config.testMode && (
              <span className="tag" title="Sign-in is skipped. You are the built-in dev user.">
                Test mode
              </span>
            )}
          </div>
          <Link to="/profile" className="user-menu-item" onClick={() => setMenuOpen(false)}>
            <UserIcon />
            Profile
          </Link>
          <button
            className="user-menu-item"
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
          className="profile-button"
          aria-expanded={menuOpen}
          aria-controls={menuId}
          aria-label={`Account: ${name}`}
          onClick={() => setMenuOpen((open) => !open)}
        >
          <Avatar name={name} src={avatarUrl} />
          <span className="sidebar-label profile-button-text">
            <span className="sidebar-name">{name}</span>
            {name !== user.email && <span className="muted small sidebar-email">{user.email}</span>}
          </span>
          <span className="sidebar-label profile-button-chevron">
            <ChevronIcon />
          </span>
        </button>
      </div>
    </aside>
  )
}

import { BrowserRouter, Navigate, Outlet, Route, Routes, useLocation, useSearchParams } from 'react-router'
import { useAuth } from './auth'
import { Brand } from './Brand'
import { Home } from './pages/Home'
import { Login } from './pages/Login'
import { Members } from './pages/Members'
import { MyProfile } from './pages/MyProfile'
import { MemberProfile } from './pages/MemberProfile'
import { Sidebar } from './Sidebar'

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<SignedOutLayout />}>
          <Route path="/login" element={<Login />} />
        </Route>

        <Route element={<SignedInLayout />}>
          <Route index element={<Home />} />
          <Route path="/profile" element={<MyProfile />} />
          <Route path="/profile/:userId" element={<MemberProfile />} />
          <Route path="/members" element={<Members />} />
        </Route>

        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  )
}

function safeNext(next: string | null) {
  if (!next || !next.startsWith('/') || next.startsWith('//') || next.startsWith('/\\')) return '/'
  if (next === '/login' || next.startsWith('/login?')) return '/'
  return next
}

function SignedInLayout() {
  const { state } = useAuth()
  const location = useLocation()

  if (state.status === 'loading') return <FullPageLoader />
  if (state.status === 'error') return <LoadError message={state.message} />
  if (state.status === 'signed-out') {
    const here = location.pathname + location.search + location.hash
    const to = here === '/' ? '/login' : `/login?next=${encodeURIComponent(here)}`
    return <Navigate to={to} replace />
  }
  return (
    <div className="app-shell">
      <Sidebar />
      <div className="app-main">
        <Outlet />
      </div>
    </div>
  )
}

function SignedOutLayout() {
  const { state } = useAuth()
  const [params] = useSearchParams()

  if (state.status === 'loading') return <FullPageLoader />
  if (state.status === 'error') return <LoadError message={state.message} />
  if (state.status === 'signed-in') return <Navigate to={safeNext(params.get('next'))} replace />

  return (
    <div className="split">
      <aside className="split-brand">
        <Brand size={40} />
        <div className="split-pitch">
          <p className="eyebrow">Members only</p>
          <h1 className="display">
            Build with
            <br />
            Generate.
          </h1>
          <p>Your projects, your team and your account, in one place.</p>
        </div>
        <span className="split-shapes" aria-hidden="true">
          <span />
          <span />
          <span />
        </span>
      </aside>
      <main className="split-main">
        <Outlet />
      </main>
    </div>
  )
}

function FullPageLoader() {
  return (
    <main className="center">
      <span className="loader" role="status" aria-label="Loading">
        <img src="/generate-logo.svg" alt="" width={40} height={40} />
      </span>
    </main>
  )
}

function LoadError({ message }: { message: string }) {
  return (
    <main className="center">
      <div className="card stack">
        <Brand />
        <h1>Can't load the portal</h1>
        <p className="error">{message}</p>
        <p className="muted">
          Is the API running? Start everything with <code>bun run dev</code>.
        </p>
      </div>
    </main>
  )
}

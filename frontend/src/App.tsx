import type { ReactNode } from 'react'
import { BrowserRouter, Navigate, Outlet, Route, Routes, useLocation, useSearchParams } from 'react-router'
import { useAuth } from './useAuth'
import { Brand } from './Brand'
import { GradientCircuitLines } from './GradientCircuitLines'
import { OutlinedLogo } from './OutlinedLogo'
import { Budgets } from './pages/Budgets'
import { EditFinanceRequest } from './pages/EditFinanceRequest'
import { Finance } from './pages/Finance'
import { FinanceRequestDetails } from './pages/FinanceRequestDetails'
import { Home } from './pages/Home'
import { Login } from './pages/Login'
import { Members } from './pages/Members'
import { MyProfile } from './pages/MyProfile'
import { MemberProfile } from './pages/MemberProfile'
import { NewOrder } from './pages/NewOrder'
import { NewReimbursement } from './pages/NewReimbursement'
import { OrgChart } from './pages/OrgChart'
import { Requests } from './pages/Requests'
import { Voucher } from './pages/Voucher'
import { Sidebar } from './Sidebar'
import { ToastProvider } from './ToastProvider'
import { Card } from './ui/Card'
import { ErrorMessage } from './ui/ErrorMessage'
import { PageHeading } from './ui/Heading'
import { darkDotGridClassName } from './ui/sharedClassNames'

export default function App() {
  return (
    <ToastProvider>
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
            <Route path="/org-chart" element={<OrgChart />} />
            <Route path="/requests" element={<Requests />} />
            <Route path="/requests/new/order" element={<NewOrder />} />
            <Route path="/requests/new/reimbursement" element={<NewReimbursement />} />
            <Route path="/requests/:requestId" element={<FinanceRequestDetails />} />
            <Route path="/requests/:requestId/edit" element={<EditFinanceRequest />} />
            <Route path="/requests/:requestId/voucher" element={<Voucher />} />
            <Route path="/finance" element={<Finance />} />
            <Route path="/finance/budgets" element={<Budgets />} />
          </Route>

          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
    </ToastProvider>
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
    <div className="min-h-dvh md:pl-18.25 print:pl-0">
      <Sidebar />
      <div className="min-w-0">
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
    <div className="grid min-h-dvh grid-cols-1 md:grid-cols-[minmax(20rem,5fr)_7fr]">
      <aside
        className={`relative isolate hidden flex-col justify-between gap-12 overflow-hidden p-10 md:flex ${darkDotGridClassName}`}
      >
        <GradientCircuitLines className="absolute top-0 -right-4 -z-1 h-[70%] lg:right-0 w-full" />
        <Brand size={40} outlined />
        <h1 className="max-w-sm font-mono text-[clamp(2.25rem,4.5vw,3.5rem)] leading-[1.05] font-bold tracking-tight">
          Build with
          <br />
          Generate.
        </h1>
      </aside>
      <main className="grid place-items-center p-6">
        <Outlet />
      </main>
    </div>
  )
}

function FullPageLoader() {
  return (
    <FullPage>
      <span role="status" aria-label="Loading">
        <OutlinedLogo size={96} animated />
      </span>
    </FullPage>
  )
}

function LoadError({ message }: { message: string }) {
  return (
    <FullPage>
      <Card className="max-w-176">
        <Brand />
        <PageHeading>Can't load the portal</PageHeading>
        <ErrorMessage error={message} />
        <p className="text-muted">
          Is the API running? Start everything with <code className="font-mono text-sm">bun run dev</code>.
        </p>
      </Card>
    </FullPage>
  )
}

function FullPage({ children }: { children: ReactNode }) {
  return <main className="grid min-h-dvh place-items-center p-6">{children}</main>
}

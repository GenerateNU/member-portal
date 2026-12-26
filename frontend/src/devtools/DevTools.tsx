import { useQuery } from '@tanstack/react-query'
import { useEffect, useMemo, useRef, type ComponentProps, type ReactNode } from 'react'
import { twMerge } from 'tailwind-merge'
import { errorMessage, getAuthConfigOptions, setTokenProvider, type AuthConfig } from '../api/client'
import { CodeIcon, XIcon } from '../icons'
import { readTestSession, startTestSession, TEST_SCREEN_LABELS, type TestScreen } from './testSession'
import { Button } from '../ui/Button'
import { SectionHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { AuthContext, useAuth, type AuthState } from '../useAuth'

const TEST_SCREENS = Object.keys(TEST_SCREEN_LABELS) as TestScreen[]

type TestAccount = { email: string; name: string; description: string }

// Not from useAuth: the dev tools have to work on the loading and error screens, which have no config.
function useAuthConfig() {
  return useQuery({ ...getAuthConfigOptions(), staleTime: Infinity })
}

/** Adds the Dev button, and shows children the account or screen picked with it. */
export function DevTools({ children }: { children: ReactNode }) {
  const auth = useAuth()
  const { data: config } = useAuthConfig()

  // Runs before AuthProvider's effect, so the first request already has the account.
  // With real sign-in, AuthProvider then replaces this with its own provider.
  useEffect(() => {
    const session = readTestSession()
    if (session && 'account' in session) setTokenProvider(async () => session.account)
  }, [])

  const value = useMemo(() => {
    const session = readTestSession()
    if (!config?.testMode || !session || !('screen' in session)) return auth
    return { ...auth, state: stateForScreen(session.screen, config) }
  }, [auth, config])

  return (
    <>
      <AuthContext value={value}>{children}</AuthContext>
      <DevToolsWidget />
    </>
  )
}

function stateForScreen(screen: TestScreen, config: AuthConfig): AuthState {
  switch (screen) {
    case 'loading':
      return { status: 'loading' }
    case 'error':
      return { status: 'error', message: 'Simulated by the dev tools' }
    default:
      return { status: 'signed-out', config, reason: screen }
  }
}

function DevToolsWidget() {
  const dialog = useRef<HTMLDialogElement>(null)
  const { data: config, error: configError, isPending } = useAuthConfig()
  const { data: accounts, error: accountsError } = useQuery({
    queryKey: ['devtools', 'accounts'],
    queryFn: async () => {
      const response = await fetch('/api/dev/accounts')
      if (!response.ok) throw new Error(`Could not load the test accounts (${response.status})`)
      return (await response.json()) as TestAccount[]
    },
    enabled: config?.testMode === true,
    staleTime: Infinity,
  })
  const error = configError ?? accountsError

  const session = readTestSession()
  const currentScreen = session && 'screen' in session ? session.screen : null
  const currentAccount = session && 'account' in session ? session.account : accounts?.[0]?.email

  return (
    <>
      {/* Sits left of the React Query devtools button. */}
      <Button
        size="small"
        className="fixed right-18 bottom-4 z-30 bg-yellow text-ink shadow-md"
        aria-haspopup="dialog"
        onClick={() => dialog.current?.showModal()}
      >
        <CodeIcon width={16} height={16} />
        Dev
      </Button>

      <dialog
        ref={dialog}
        aria-labelledby="dev-tools-title"
        className="m-auto max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] max-w-2xl overflow-y-auto border border-ink bg-white text-ink backdrop:bg-ink/50"
        onClick={(e) => {
          // The content fills the dialog, so only the backdrop targets the dialog itself.
          if (e.target === e.currentTarget) e.currentTarget.close()
        }}
      >
        <div className="flex flex-col gap-6 p-6">
          <div className="flex items-start justify-between gap-4">
            <div>
              <h2 id="dev-tools-title" className="font-mono text-2xl leading-tight font-bold tracking-tight">
                Dev tools
              </h2>
              <p className="text-gray-500">Switching reloads this page and affects only this tab.</p>
            </div>
            <button
              type="button"
              className="grid size-9 flex-none place-items-center hover:bg-gray-100"
              aria-label="Close dev tools"
              onClick={() => dialog.current?.close()}
            >
              <XIcon />
            </button>
          </div>

          {isPending && <p className="text-gray-500">Loading accounts…</p>}
          {error && <Notice role="alert">{errorMessage(error, 'Could not reach the API')}</Notice>}
          {config && !config.testMode && (
            <Notice>
              The API is using real sign-in. Set <code className="font-mono">TEST_MODE=true</code> in{' '}
              <code className="font-mono">.env</code> and restart it to switch accounts here.
            </Notice>
          )}
          {config?.testMode && accounts && (
            <>
              <section>
                <SectionHeading>Sign in as</SectionHeading>
                <div className="mt-2 grid gap-2 sm:grid-cols-2">
                  {accounts.map(({ email, name, description }) => (
                    <SessionButton
                      key={email}
                      current={!currentScreen && email === currentAccount}
                      onClick={() => startTestSession({ account: email })}
                    >
                      <span className="font-semibold">{name}</span>
                      <span className="text-sm text-gray-600">{description}</span>
                    </SessionButton>
                  ))}
                </div>
              </section>
              <section>
                <SectionHeading>Show screen</SectionHeading>
                <div className="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-4">
                  {TEST_SCREENS.map((screen) => (
                    <SessionButton
                      key={screen}
                      current={screen === currentScreen}
                      onClick={() => startTestSession({ screen })}
                    >
                      <span className="font-semibold">{TEST_SCREEN_LABELS[screen]}</span>
                    </SessionButton>
                  ))}
                </div>
              </section>
            </>
          )}
        </div>
      </dialog>
    </>
  )
}

function SessionButton({ current, className, ...props }: ComponentProps<'button'> & { current: boolean }) {
  return (
    <button
      type="button"
      aria-current={current || undefined}
      className={twMerge(
        'flex flex-col border border-gray-300 px-3 py-2 text-left leading-snug transition-colors duration-120 hover:border-ink hover:bg-gray-100',
        current && 'border-ink bg-yellow/30 hover:bg-yellow/30',
        className,
      )}
      {...props}
    />
  )
}

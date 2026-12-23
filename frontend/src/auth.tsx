import { createClient, type SupabaseClient } from '@supabase/supabase-js'
import { useQueryClient } from '@tanstack/react-query'
import { createContext, use, useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import {
  errorMessage,
  getAuthConfig,
  getMe,
  setTokenProvider,
  setUnauthorizedHandler,
  type AuthConfig,
  type CurrentUser,
} from './api/client'
import { capabilityCatalogOptions } from './capabilities'

export type SignedOutReason = 'expired' | 'signed-out'

type AuthState =
  | { status: 'loading' }
  | { status: 'error'; message: string }
  | { status: 'signed-out'; config: AuthConfig; reason?: SignedOutReason }
  | { status: 'signed-in'; config: AuthConfig; user: CurrentUser; avatarUrl?: string }

type AuthContextValue = {
  state: AuthState
  signIn: (email: string, password: string) => Promise<string | null>
  signOut: () => Promise<void>
  patchCurrentUserLocally: (patch: Partial<CurrentUser>) => void
}

const AuthContext = createContext<AuthContextValue | null>(null)

// One Supabase client per page; effects can run twice (StrictMode) and must reuse it.
let supabaseClient: SupabaseClient | null = null
function getSupabase(config: AuthConfig) {
  supabaseClient ??= createClient(config.supabaseUrl, config.supabasePublishableKey)
  return supabaseClient
}

async function findAvatarUrl(user: CurrentUser): Promise<string | undefined> {
  const meta = (await supabaseClient?.auth.getSession())?.data.session?.user.user_metadata
  const fromAccount = meta?.avatar_url ?? meta?.picture
  if (typeof fromAccount === 'string' && fromAccount) return fromAccount
  const github = user.profile?.github_username
  return github ? `https://github.com/${encodeURIComponent(github)}.png?size=96` : undefined
}

function hasStoredSession(config: AuthConfig) {
  try {
    const ref = new URL(config.supabaseUrl).hostname.split('.')[0]
    return localStorage.getItem(`sb-${ref}-auth-token`) !== null
  } catch {
    return false
  }
}

export function useAuth() {
  const ctx = use(AuthContext)
  if (!ctx) throw new Error('useAuth must be used inside <AuthProvider>')
  return ctx
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient()
  const [state, setState] = useState<AuthState>({ status: 'loading' })
  const [supabase, setSupabase] = useState<SupabaseClient | null>(null)
  // Landing signed-out without the user asking means an existing session expired or was rejected.
  const hadSession = useRef(false)
  const signingOut = useRef(false)
  const loadedSessionUserId = useRef<string | null>(null)

  const showSignedOut = useCallback((config: AuthConfig) => {
    const reason: SignedOutReason | undefined = signingOut.current
      ? 'signed-out'
      : hadSession.current
        ? 'expired'
        : undefined
    hadSession.current = false
    signingOut.current = false
    loadedSessionUserId.current = null
    // Don't let the next user see this one's cached data.
    queryClient.clear()
    // Clearing a rejected session fires SIGNED_OUT afterwards; keep the reason we already have.
    setState((prev) =>
      prev.status === 'signed-out' && !reason ? prev : { status: 'signed-out', config, reason },
    )
  }, [queryClient])

  const endRejectedSession = useCallback(
    (config: AuthConfig) => {
      showSignedOut(config)
      void supabaseClient?.auth.signOut({ scope: 'local' })
    },
    [showSignedOut],
  )

  const loadUser = useCallback(
    async (config: AuthConfig, sessionUserId?: string) => {
      void queryClient.prefetchQuery(capabilityCatalogOptions())
      const { data, error, response } = await getMe()
      if (data) {
        loadedSessionUserId.current = sessionUserId ?? null
        setState({ status: 'signed-in', config, user: data, avatarUrl: await findAvatarUrl(data) })
      } else if (response?.status === 401) endRejectedSession(config)
      else setState({ status: 'error', message: errorMessage(error, 'Could not load your account') })
    },
    [endRejectedSession, queryClient],
  )

  useEffect(() => {
    let cancelled = false
    let unsubscribe = () => {}
    ;(async () => {
      const { data: config, error } = await getAuthConfig()
      if (cancelled) return
      if (!config) {
        setState({ status: 'error', message: errorMessage(error, 'Could not reach the API') })
        return
      }
      if (config.testMode) {
        await loadUser(config)
        return
      }

      hadSession.current = hasStoredSession(config)
      const client = getSupabase(config)
      setSupabase(client)
      setTokenProvider(async () => (await client.auth.getSession()).data.session?.access_token ?? null)
      setUnauthorizedHandler(() => endRejectedSession(config))

      const { data } = client.auth.onAuthStateChange((event, session) => {
        if (event === 'TOKEN_REFRESHED' || event === 'USER_UPDATED') return
        if (session) hadSession.current = true
        // Supabase re-sends SIGNED_IN for the same session every time the tab regains focus.
        if (session && session.user.id === loadedSessionUserId.current) return
        // Defer: Supabase holds a lock during this callback, and loadUser reads the session.
        setTimeout(() => {
          if (session) void loadUser(config, session.user.id)
          else showSignedOut(config)
        })
      })
      unsubscribe = () => data.subscription.unsubscribe()
    })()
    return () => {
      cancelled = true
      unsubscribe()
      setUnauthorizedHandler(() => {})
    }
  }, [loadUser, endRejectedSession, showSignedOut])

  const signIn = useCallback(
    async (email: string, password: string) => {
      if (!supabase) return 'Sign-in is not available'
      const { error } = await supabase.auth.signInWithPassword({ email, password })
      return error ? error.message : null
    },
    [supabase],
  )

  const signOut = useCallback(async () => {
    if (!supabase) return
    signingOut.current = true
    const { error } = await supabase.auth.signOut()
    if (error) signingOut.current = false
  }, [supabase])

  const patchCurrentUserLocally = useCallback((patch: Partial<CurrentUser>) => {
    setState((prev) => (prev.status === 'signed-in' ? { ...prev, user: { ...prev.user, ...patch } } : prev))
  }, [])

  const value = useMemo(() => ({ state, signIn, signOut, patchCurrentUserLocally }), [state, signIn, signOut, patchCurrentUserLocally])
  return <AuthContext value={value}>{children}</AuthContext>
}

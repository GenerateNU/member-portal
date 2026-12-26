import { createContext, use } from 'react'
import type { AuthConfig, CurrentUser } from './api/client'

export type SignedOutReason = 'expired' | 'signed-out'

export type AuthState =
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

export const AuthContext = createContext<AuthContextValue | null>(null)

export function useAuth() {
  const ctx = use(AuthContext)
  if (!ctx) throw new Error('useAuth must be used inside <AuthProvider>')
  return ctx
}

// Who or what the dev tools make test mode start as. Per tab, so two tabs can be two accounts.
const STORAGE_KEY = 'member-portal:test-session'

export const TEST_SCREEN_LABELS = {
  'signed-out': 'Signed out',
  expired: 'Session expired',
  loading: 'Loading',
  error: 'Load error',
}

export type TestScreen = keyof typeof TEST_SCREEN_LABELS

type TestSession = { account: string } | { screen: TestScreen }

export function readTestSession(): TestSession | null {
  const stored = sessionStorage.getItem(STORAGE_KEY)
  return stored ? (JSON.parse(stored) as TestSession) : null
}

// Reloading drops everything the previous account had loaded.
export function startTestSession(session: TestSession) {
  sessionStorage.setItem(STORAGE_KEY, JSON.stringify(session))
  window.location.reload()
}

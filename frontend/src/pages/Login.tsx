import { useState, type FormEvent } from 'react'
import { useAuth } from '../auth'
import { Brand } from '../Brand'

export function Login() {
  const { state, signIn } = useAuth()
  const [error, setError] = useState<string | null>(null)
  const [pending, setPending] = useState(false)
  if (state.status !== 'signed-out') return null
  const { config, reason } = state

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = new FormData(e.currentTarget)
    setPending(true)
    setError(await signIn(String(form.get('email')), String(form.get('password'))))
    setPending(false)
  }

  return (
    <form className="card stack login" onSubmit={onSubmit}>
      <span className="login-brand">
        <Brand />
      </span>
      <div>
        <h1>Sign in</h1>
        <p className="muted">Use your Generate portal account.</p>
      </div>
      {reason === 'expired' && !error && (
        <p className="notice" role="status">
          Your session expired or is no longer valid. Sign in again to continue.
        </p>
      )}
      {reason === 'signed-out' && !error && (
        <p className="notice" role="status">
          You've signed out.
        </p>
      )}
      <label>
        Email
        <input name="email" type="email" autoComplete="email" required autoFocus />
      </label>
      <label>
        Password
        <input name="password" type="password" autoComplete="current-password" required />
      </label>
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      <button type="submit" disabled={pending} aria-busy={pending || undefined}>
        Sign in
      </button>
      <p className="muted small">
        No account? <a href={`${config.portalUrl}/signup`}>Sign up on the portal</a> ·{' '}
        <a href={`${config.portalUrl}/forgot-password`}>Forgot password</a>
      </p>
    </form>
  )
}

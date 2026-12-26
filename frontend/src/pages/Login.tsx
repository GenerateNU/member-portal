import { useState, type FormEvent } from 'react'
import { useAuth } from '../useAuth'
import { Brand } from '../Brand'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { Input } from '../ui/FormControls'
import { PageHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { textLinkClassName } from '../ui/sharedClassNames'

const fieldLabelClassName = 'flex flex-col gap-1 text-sm font-medium'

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
    <Card className="max-w-sm">
      <form className="flex flex-col gap-4" onSubmit={onSubmit}>
        <span className="md:hidden">
          <Brand />
        </span>
        <div>
          <PageHeading>Sign in</PageHeading>
          <p className="text-gray-500">Use your Generate portal account.</p>
        </div>
        {reason === 'expired' && !error && (
          <Notice role="status">Your session expired or is no longer valid. Sign in again to continue.</Notice>
        )}
        {reason === 'signed-out' && !error && <Notice role="status">You've signed out.</Notice>}
        <label className={fieldLabelClassName}>
          Email
          <Input name="email" type="email" autoComplete="email" required autoFocus />
        </label>
        <label className={fieldLabelClassName}>
          Password
          <Input name="password" type="password" autoComplete="current-password" required />
        </label>
        {error && (
          <p className="text-sm text-red-700" role="alert">
            {error}
          </p>
        )}
        <Button type="submit" busy={pending}>
          Sign in
        </Button>
        <p className="text-sm text-gray-500">
          No account?{' '}
          <a className={textLinkClassName} href={`${config.portalUrl}/signup`}>
            Sign up on the portal
          </a>{' '}
          ·{' '}
          <a className={textLinkClassName} href={`${config.portalUrl}/forgot-password`}>
            Forgot password
          </a>
        </p>
      </form>
    </Card>
  )
}

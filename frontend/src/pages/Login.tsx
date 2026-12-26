import { useState, type FormEvent } from 'react'
import { useAuth } from '../useAuth'
import { Brand } from '../Brand'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { ErrorText } from '../ui/ErrorText'
import { Input } from '../ui/FormControls'
import { PageHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { MutedText } from '../ui/MutedText'
import { TextLink } from '../ui/TextLink'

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
          <MutedText>Use your Generate portal account.</MutedText>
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
        {error && <ErrorText role="alert">{error}</ErrorText>}
        <Button type="submit" busy={pending}>
          Sign in
        </Button>
        <MutedText small>
          No account? <TextLink href={`${config.portalUrl}/signup`}>Sign up on the portal</TextLink> ·{' '}
          <TextLink href={`${config.portalUrl}/forgot-password`}>Forgot password</TextLink>
        </MutedText>
      </form>
    </Card>
  )
}

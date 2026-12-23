import { useMutation } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { errorMessage, setPreferredNameMutation } from '../api/client'
import { CapabilityList } from '../CapabilityList'
import { useAuth } from '../auth'
import { Avatar } from '../Avatar'
import { currentUserDisplayName } from '../names'
import { ROLE_LABELS } from '../roles'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { Detail, DetailList } from '../ui/DetailList'
import { Input } from '../ui/FormControls'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'

export function MyProfile() {
  const { state, patchCurrentUserLocally } = useAuth()
  const [draft, setDraft] = useState<string | null>(null)
  const save = useMutation({
    ...setPreferredNameMutation(),
    onSuccess: (_, { body }) => {
      patchCurrentUserLocally({ preferredName: body.preferredName || undefined })
      setDraft(null)
    },
  })

  if (state.status !== 'signed-in') return null
  const { user, config, avatarUrl } = state
  const profile = user.profile
  const name = currentUserDisplayName(user)
  const preferred = draft ?? user.preferredName ?? ''

  function submit(e: FormEvent) {
    e.preventDefault()
    save.mutate({ body: { preferredName: preferred.trim() } })
  }

  return (
    <Page>
      <Card>
        <div className="flex items-center gap-4">
          <Avatar name={name} src={avatarUrl} size={72} />
          <div>
            <h1>{name}</h1>
            <p className="text-muted">{user.email}</p>
          </div>
        </div>

        {profile ? (
          <DetailList>
            <Detail term="Name">{profile.full_name}</Detail>
            <Detail term="NUID">{profile.nuid}</Detail>
            <Detail term="Role">{ROLE_LABELS[user.role]}</Detail>
            {profile.major && <Detail term="Major">{profile.major}</Detail>}
            {profile.graduation_year ? <Detail term="Graduation">{profile.graduation_year}</Detail> : null}
            {profile.github_username && (
              <Detail term="GitHub">
                <a href={`https://github.com/${encodeURIComponent(profile.github_username)}`}>
                  {profile.github_username}
                </a>
              </Detail>
            )}
          </DetailList>
        ) : (
          <Notice>
            Your portal profile isn't set up yet. <a href={config.portalUrl}>Finish it on the portal</a>.
          </Notice>
        )}

        {profile && (
          <p className="text-sm text-muted">
            To change these details, edit your profile on <a href={config.portalUrl}>the Generate portal</a>.
          </p>
        )}
      </Card>

      <Card>
        <h2>Preferred name</h2>
        <form className="flex gap-2" onSubmit={submit}>
          <Input
            className="flex-1"
            value={preferred}
            onChange={(e) => setDraft(e.target.value)}
            placeholder={profile?.full_name || 'What should we call you?'}
            maxLength={100}
            aria-label="Preferred name"
          />
          <Button
            type="submit"
            busy={save.isPending}
            disabled={preferred.trim() === (user.preferredName ?? '')}
          >
            Save
          </Button>
        </form>
        {save.error && <p className="text-sm text-danger">{errorMessage(save.error)}</p>}
      </Card>

      <Card>
        <h2>Access</h2>
        {user.expired ? (
          <Notice>
            Your account expired on {new Date(user.expiresAt!).toLocaleDateString()}, so it has no access. Ask an
            admin to renew it.
          </Notice>
        ) : (
          user.expiresAt && (
            <p className="text-sm text-muted">
              Your account expires on {new Date(user.expiresAt).toLocaleDateString()}.
            </p>
          )
        )}
        {user.capabilities.length > 0 ? (
          <CapabilityList held={user.capabilities} />
        ) : (
          !user.expired && <p className="text-muted">No access yet.</p>
        )}
      </Card>
    </Page>
  )
}

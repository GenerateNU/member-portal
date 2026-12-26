import { useMutation } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { errorMessage, setPreferredNameMutation } from '../api/client'
import { CapabilityList } from '../CapabilityList'
import { useAuth } from '../useAuth'
import { Avatar } from '../Avatar'
import { currentUserDisplayName } from '../names'
import { ROLE_LABELS } from '../roles'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { Detail, DetailList } from '../ui/DetailList'
import { Input } from '../ui/FormControls'
import { PageHeading, SectionHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'
import { textLinkClassName } from '../ui/sharedClassNames'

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
            <PageHeading>{name}</PageHeading>
            <p className="text-gray-500">{user.email}</p>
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
                <a
                  className={textLinkClassName}
                  href={`https://github.com/${encodeURIComponent(profile.github_username)}`}
                >
                  {profile.github_username}
                </a>
              </Detail>
            )}
          </DetailList>
        ) : (
          <Notice>
            Your portal profile isn't set up yet.{' '}
            <a className={textLinkClassName} href={config.portalUrl}>
              Finish it on the portal
            </a>
            .
          </Notice>
        )}

        {profile && (
          <p className="text-sm text-gray-500">
            To change these details, edit your profile on{' '}
            <a className={textLinkClassName} href={config.portalUrl}>
              the Generate portal
            </a>
            .
          </p>
        )}
      </Card>

      <Card>
        <SectionHeading>Preferred name</SectionHeading>
        <form className="flex gap-2" onSubmit={submit}>
          <Input
            className="flex-1"
            value={preferred}
            onChange={(e) => setDraft(e.target.value)}
            placeholder={profile?.full_name || 'What should we call you?'}
            maxLength={100}
            aria-label="Preferred name"
          />
          <Button type="submit" busy={save.isPending} disabled={preferred.trim() === (user.preferredName ?? '')}>
            Save
          </Button>
        </form>
        {save.error && <p className="text-sm text-red-700">{errorMessage(save.error)}</p>}
      </Card>

      <Card>
        <SectionHeading>Access</SectionHeading>
        {user.expired ? (
          <Notice>
            Your account expired on {new Date(user.expiresAt!).toLocaleDateString()}, so it has no access. Ask an admin
            to renew it.
          </Notice>
        ) : (
          user.expiresAt && (
            <p className="text-sm text-gray-500">
              Your account expires on {new Date(user.expiresAt).toLocaleDateString()}.
            </p>
          )
        )}
        {user.capabilities.length > 0 ? (
          <CapabilityList held={user.capabilities} />
        ) : (
          !user.expired && <p className="text-gray-500">No access yet.</p>
        )}
      </Card>
    </Page>
  )
}

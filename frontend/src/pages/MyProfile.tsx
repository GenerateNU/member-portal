import { useMutation } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { errorMessage, setPreferredNameMutation } from '../api/client'
import { BRANCHES } from '../branches'
import { BranchLabel } from '../BranchLabel'
import { CapabilityList } from '../CapabilityList'
import { useAuth } from '../useAuth'
import { formatDate } from '../dates'
import { canEditEveryBranch } from '../memberEditing'
import { BranchSelect } from '../Membership'
import { currentUserDisplayName } from '../names'
import { ProfileHeader } from '../ProfileHeader'
import { isChiefOrAbove, ROLE_LABELS } from '../roles'
import { TeamEditor } from '../TeamEditor'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { Detail, DetailList } from '../ui/DetailList'
import { ErrorText } from '../ui/ErrorText'
import { Input } from '../ui/FormControls'
import { SectionHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'
import { MutedText } from '../ui/MutedText'
import { TextLink } from '../ui/TextLink'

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
  const canEditBranch = canEditEveryBranch(user)
  const canEditTeam = isChiefOrAbove(user)
  const preferred = draft ?? user.preferredName ?? ''

  function submit(e: FormEvent) {
    e.preventDefault()
    save.mutate({ body: { preferredName: preferred.trim() } })
  }

  return (
    <Page>
      <Card>
        <ProfileHeader name={name} email={user.email} avatarUrl={avatarUrl} />

        {profile ? (
          <DetailList>
            <Detail term="Name">{profile.full_name}</Detail>
            <Detail term="NUID">{profile.nuid}</Detail>
            {profile.major && <Detail term="Major">{profile.major}</Detail>}
            {profile.graduation_year ? <Detail term="Graduation">{profile.graduation_year}</Detail> : null}
            {profile.github_username && (
              <Detail term="GitHub">
                <TextLink href={`https://github.com/${encodeURIComponent(profile.github_username)}`}>
                  {profile.github_username}
                </TextLink>
              </Detail>
            )}
          </DetailList>
        ) : (
          <Notice>
            Your portal profile isn't set up yet. <TextLink href={config.portalUrl}>Finish it on the portal</TextLink>.
          </Notice>
        )}

        {profile && (
          <MutedText small>
            To change these details, edit your profile on{' '}
            <TextLink href={config.portalUrl}>the Generate portal</TextLink>.
          </MutedText>
        )}
      </Card>

      <Card>
        <SectionHeading>Membership</SectionHeading>
        <DetailList className="items-baseline gap-y-3">
          <Detail term="Role">{ROLE_LABELS[user.role]}</Detail>
          <Detail term="Branch">
            {canEditBranch ? (
              <BranchSelect
                user={user}
                branches={BRANCHES}
                onSaved={({ branch }) => patchCurrentUserLocally({ branch })}
              />
            ) : (
              <BranchLabel branch={user.branch} />
            )}
          </Detail>
          <Detail term="Team">
            {canEditTeam ? (
              <TeamEditor user={user} onSaved={({ team }) => patchCurrentUserLocally({ team })} />
            ) : (
              (user.team?.name ?? 'None')
            )}
          </Detail>
        </DetailList>
        {!canEditBranch && (
          <MutedText small>
            {canEditTeam
              ? 'Only an executive director or admin can change your branch.'
              : 'Only chiefs and above can change branches and teams.'}
          </MutedText>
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
        {save.error && <ErrorText>{errorMessage(save.error)}</ErrorText>}
      </Card>

      <Card>
        <SectionHeading>Access</SectionHeading>
        {user.expired ? (
          <Notice>
            Your account expired on {formatDate(user.expiresAt!)}, so it has no access. Ask an admin to renew it.
          </Notice>
        ) : (
          user.expiresAt && <MutedText small>Your account expires on {formatDate(user.expiresAt)}.</MutedText>
        )}
        {(!user.expired || user.capabilities.length > 0) && <CapabilityList held={user.capabilities} />}
      </Card>
    </Page>
  )
}

import { useMutation } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { setPreferredNameMutation } from '../api/client'
import { BranchLabel } from '../BranchLabel'
import { CapabilityList } from '../CapabilityList'
import { canManageBranches, canManageTeams } from '../capabilities'
import { useAuth } from '../useAuth'
import { formatDate } from '../dates'
import { canEditEveryBranch } from '../memberEditing'
import { BranchSelect } from '../Membership'
import { currentUserDisplayName } from '../names'
import { ProfileHeader } from '../ProfileHeader'
import { ROLE_LABELS } from '../roles'
import { TeamEditor } from '../TeamEditor'
import { teamLabel } from '../teams'
import { Button } from '../ui/Button'
import { Card } from '../ui/Card'
import { Detail, DetailList } from '../ui/DetailList'
import { ErrorMessage } from '../ui/ErrorMessage'
import { Input } from '../ui/FormControls'
import { SectionHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'
import { TextLink } from '../ui/TextLink'
import { useToast } from '../useToast'

export function MyProfile() {
  const { state, patchCurrentUserLocally } = useAuth()
  const [draft, setDraft] = useState<string | null>(null)
  const showToast = useToast()
  const save = useMutation({
    ...setPreferredNameMutation(),
    onSuccess: (_, { body }) => {
      patchCurrentUserLocally({ preferredName: body.preferredName || undefined })
      setDraft(null)
      showToast(body.preferredName ? `Preferred name changed to ${body.preferredName}.` : 'Preferred name removed.')
    },
  })

  if (state.status !== 'signed-in') return null
  const { user, config, avatarUrl } = state
  const profile = user.profile
  const name = currentUserDisplayName(user)
  const canEditBranch = canManageBranches(user) && canEditEveryBranch(user)
  const canEditTeam = canManageTeams(user)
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
          <p className="text-sm text-muted">
            To change these details, edit your profile on{' '}
            <TextLink href={config.portalUrl}>the Generate portal</TextLink>.
          </p>
        )}
      </Card>

      <Card>
        <SectionHeading>Membership</SectionHeading>
        <DetailList className="items-baseline gap-y-3">
          <Detail term="Role">{ROLE_LABELS[user.role]}</Detail>
          <Detail term="Branch">
            {canEditBranch ? (
              <BranchSelect user={user} onSaved={({ branch, team }) => patchCurrentUserLocally({ branch, team })} />
            ) : (
              <BranchLabel branchId={user.branch} />
            )}
          </Detail>
          <Detail term="Team">
            {canEditTeam ? (
              <TeamEditor user={user} onSaved={({ team }) => patchCurrentUserLocally({ team })} />
            ) : user.team ? (
              teamLabel(user.team)
            ) : (
              'None'
            )}
          </Detail>
        </DetailList>
        {!canEditBranch && (
          <p className="text-sm text-muted">
            You need the “Manage branches” and “Edit all branches” capabilities to change your own branch.
          </p>
        )}
        {!canEditTeam && <p className="text-sm text-muted">You need the “Manage teams” capability to change teams.</p>}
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
        <ErrorMessage error={save.error} />
      </Card>

      <Card>
        <SectionHeading>Access</SectionHeading>
        {user.expired ? (
          <Notice>
            Your account expired on {formatDate(user.expiresAt!)}, so it has no access. Ask an admin to renew it.
          </Notice>
        ) : (
          user.expiresAt && <p className="text-sm text-muted">Your account expires on {formatDate(user.expiresAt)}.</p>
        )}
        {(!user.expired || user.capabilities.length > 0) && <CapabilityList held={user.capabilities} />}
      </Card>
    </Page>
  )
}

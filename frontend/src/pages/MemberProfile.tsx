import { useQuery } from '@tanstack/react-query'
import { Link, Navigate, useLocation, useParams } from 'react-router'
import { getUserOptions } from '../api/client'
import { BranchLabel } from '../BranchLabel'
import { CapabilityHistory } from '../CapabilityHistory'
import { CapabilityEditor, CapabilityList, capabilityListClassName, capabilityRowClassName } from '../CapabilityList'
import { useAuth } from '../useAuth'
import { describeExpiry } from '../accountExpiry'
import {
  canGrantCapabilities,
  canManageTeams,
  canManageUsers,
  heldCapabilitiesFromGrants,
  holdsAnyCapability,
} from '../capabilities'
import { formatDate } from '../dates'
import { AccountExpiryEditor, BranchSelect, RoleSelect } from '../Membership'
import { canChangeBranchOf, canEditEveryBranch, whyCannotEdit } from '../memberEditing'
import { ProfileHeader } from '../ProfileHeader'
import { ROLE_LABELS, rolesEditableBy } from '../roles'
import { SkeletonGroup, Skeleton, SkeletonLine } from '../Skeleton'
import { TeamEditor } from '../TeamEditor'
import { teamLabel } from '../teams'
import { memberDisplayName } from '../names'
import { BackButton } from '../ui/BackButton'
import { Card } from '../ui/Card'
import { Detail, DetailList } from '../ui/DetailList'
import { ErrorMessage } from '../ui/ErrorMessage'
import { PageHeading, SectionHeading } from '../ui/Heading'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'
import { fadeInClassName, textLinkClassName } from '../ui/sharedClassNames'

export function MemberProfile() {
  const { state } = useAuth()
  const { openedFromPath } = (useLocation().state ?? {}) as { openedFromPath?: string }
  const back =
    openedFromPath === '/org-chart'
      ? { to: openedFromPath, label: 'Back to org chart' }
      : { to: '/members', label: 'Back to members' }
  const userId = useParams().userId!
  const query = useQuery(getUserOptions({ path: { userId } }))

  if (state.status !== 'signed-in') return null
  const me = state.user
  if (userId === me.id) return <Navigate to="/profile" replace />
  if (query.error?.status === 422) return <Navigate to="/members" replace />

  if (query.isPending) return <MemberProfileSkeleton back={back} />
  if (query.isError) {
    return (
      <Page>
        <Card>
          <PageHeading>Can't load this profile</PageHeading>
          <ErrorMessage error={query.error} />
          <p>
            <Link to={back.to} className={textLinkClassName}>
              {back.label}
            </Link>
          </p>
        </Card>
      </Page>
    )
  }

  const user = query.data
  const name = memberDisplayName(user)
  const editableRoles = rolesEditableBy(me)
  const cannotEditReason = whyCannotEdit(me, user)
  const canEdit = !cannotEditReason
  const canEditBranch = canChangeBranchOf(me, user)
  const canGrant = canGrantCapabilities(me)
  const seesGrants = canManageUsers(me)
  const canEditRole = canEdit && holdsAnyCapability(me, 'access_admin', 'edit_roles')
  const canEditTeam = canEdit && canManageTeams(me)
  const canEditExpiry = canEdit && holdsAnyCapability(me, 'access_admin', 'edit_account_expiry') && !user.alwaysAdmin
  // Once an account expires it holds nothing, but its grants are kept: show those, so they can still be edited.
  const shownCapabilities = user.expired ? heldCapabilitiesFromGrants(user.grants) : user.capabilities

  return (
    <Page key={user.id}>
      <BackButton {...back} />
      <Card className={fadeInClassName}>
        <ProfileHeader name={name} email={user.email} />
        <DetailList>
          {user.fullName && <Detail term="Name">{user.fullName}</Detail>}
          {user.nuid && <Detail term="NUID">{user.nuid}</Detail>}
          <Detail term="Joined">{formatDate(user.createdAt)}</Detail>
        </DetailList>
      </Card>

      <Card className={fadeInClassName}>
        <SectionHeading>Membership</SectionHeading>
        {cannotEditReason && seesGrants && <p className="text-sm text-muted">{cannotEditReason}</p>}
        <DetailList className="items-baseline gap-y-3">
          <Detail term="Role">
            {canEditRole ? <RoleSelect user={user} roles={editableRoles} /> : ROLE_LABELS[user.role]}
          </Detail>
          <Detail term="Branch">
            {canEditBranch ? (
              <BranchSelect user={user} onlyBranchId={canEditEveryBranch(me) ? undefined : me.branch} />
            ) : (
              <BranchLabel branchId={user.branch} />
            )}
          </Detail>
          <Detail term="Team">
            {canEditTeam ? <TeamEditor user={user} /> : user.team ? teamLabel(user.team) : 'None'}
          </Detail>
          <Detail term="Expiry">{canEditExpiry ? <AccountExpiryEditor user={user} /> : describeExpiry(user)}</Detail>
        </DetailList>
      </Card>

      <Card className={fadeInClassName}>
        <SectionHeading>Access</SectionHeading>
        {user.expired && (
          <Notice>
            This account expired on {formatDate(user.expiresAt!)}, so{' '}
            {seesGrants ? 'none of this counts' : 'it holds no capabilities'} until it is renewed.
          </Notice>
        )}
        {canGrant && canEdit ? (
          <CapabilityEditor userId={user.id} held={shownCapabilities} grants={user.grants} />
        ) : (
          (!user.expired || seesGrants) && <CapabilityList held={shownCapabilities} />
        )}
        {canGrant && <CapabilityHistory userId={user.id} />}
      </Card>
    </Page>
  )
}

function MemberProfileSkeleton({ back }: { back: { to: string; label: string } }) {
  return (
    <Page>
      <BackButton {...back} />
      <SkeletonGroup label="Loading profile">
        <div className="flex flex-col gap-4">
          <Card>
            <div className="flex items-center gap-4">
              <Skeleton circle width={72} height={72} />
              <div className="flex min-w-0 flex-1 flex-col">
                <SkeletonLine width="11rem" height="1.25rem" className="text-2xl leading-tight" />
                <SkeletonLine width="13rem" height="0.875rem" />
              </div>
            </div>
            <DetailListSkeleton widths={['8rem', '6rem', '5rem']} />
          </Card>
          <Card>
            <SectionHeading>Membership</SectionHeading>
            <DetailListSkeleton widths={['6rem', '6rem', '7rem', '8rem']} />
          </Card>
          <Card>
            <SectionHeading>Access</SectionHeading>
            <ul className={capabilityListClassName}>
              {['9rem', '11rem'].map((w) => (
                <li key={w} className={capabilityRowClassName}>
                  <SkeletonLine width={w} height="0.875rem" />
                  <SkeletonLine width="60%" height="0.75em" className="text-sm" />
                </li>
              ))}
            </ul>
          </Card>
        </div>
      </SkeletonGroup>
    </Page>
  )
}

function DetailListSkeleton({ widths }: { widths: string[] }) {
  return (
    <DetailList>
      {widths.map((width, i) => (
        <Detail key={i} term={<SkeletonLine width="3rem" height="0.875rem" />}>
          <SkeletonLine width={width} height="0.875rem" />
        </Detail>
      ))}
    </DetailList>
  )
}

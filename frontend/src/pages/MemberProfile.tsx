import { useQuery } from '@tanstack/react-query'
import { Link, Navigate, useParams } from 'react-router'
import { errorMessage, getUserOptions } from '../api/client'
import { CapabilityHistory } from '../CapabilityHistory'
import { CapabilityEditor, CapabilityList, capabilityListClassName, capabilityRowClassName } from '../CapabilityList'
import { useAuth } from '../auth'
import { Avatar } from '../Avatar'
import { canGrantCapabilities, grantsIncludeAdmin, heldCapabilitiesFromGrants, holdsAnyCapability } from '../capabilities'
import { describeExpiry } from '../accountExpiry'
import { AccountExpiryEditor, RoleSelect } from '../Membership'
import { ROLE_LABELS } from '../roles'
import { SkeletonGroup, Skeleton, SkeletonLine } from '../Skeleton'
import { memberDisplayName } from '../names'
import { ChevronLeftIcon } from '../icons'
import { Card } from '../ui/Card'
import { Detail, DetailList } from '../ui/DetailList'
import { Notice } from '../ui/Notice'
import { Page } from '../ui/Page'

const fadeInClassName = 'animate-fade-in motion-reduce:animate-none'

export function MemberProfile() {
  const { state } = useAuth()
  const userId = Number(useParams().userId)
  const valid = Number.isSafeInteger(userId) && userId > 0
  const query = useQuery({ ...getUserOptions({ path: { userId } }), enabled: valid })

  if (state.status !== 'signed-in') return null
  const me = state.user
  if (!valid) return <Navigate to="/members" replace />
  if (userId === me.id) return <Navigate to="/profile" replace />

  if (query.isPending) return <MemberProfileSkeleton />
  if (query.isError) {
    return (
      <Page>
        <Card>
          <h1>Can't load this profile</h1>
          <p className="text-sm text-danger">{errorMessage(query.error)}</p>
          <p>
            <Link to="/members">Back to members</Link>
          </p>
        </Card>
      </Page>
    )
  }

  const user = query.data
  const name = memberDisplayName(user)
  const canGrant = canGrantCapabilities(me)
  const canEditRole = holdsAnyCapability(me, 'access_admin', 'edit_roles')
  const canEditExpiry = holdsAnyCapability(me, 'access_admin', 'edit_account_expiry') && !grantsIncludeAdmin(user.grants)
  // Once an account expires it holds nothing, but its grants are kept: show those, so they can still be edited.
  const shownCapabilities = user.expired ? heldCapabilitiesFromGrants(user.grants) : user.capabilities

  return (
    <Page key={user.id}>
      <BackLink />
      <Card className={fadeInClassName}>
        <div className="flex items-center gap-4">
          <Avatar name={name} size={72} />
          <div>
            <h1>{name}</h1>
            {user.email && <p className="text-muted">{user.email}</p>}
          </div>
        </div>
        <DetailList>
          {user.fullName && <Detail term="Name">{user.fullName}</Detail>}
          {user.nuid && <Detail term="NUID">{user.nuid}</Detail>}
          <Detail term="Joined">{new Date(user.createdAt).toLocaleDateString()}</Detail>
        </DetailList>
      </Card>

      <Card className={fadeInClassName}>
        <h2>Membership</h2>
        <DetailList className="items-baseline gap-y-3">
          <Detail term="Role">{canEditRole ? <RoleSelect user={user} /> : ROLE_LABELS[user.role]}</Detail>
          <Detail term="Expiry">{canEditExpiry ? <AccountExpiryEditor user={user} /> : describeExpiry(user)}</Detail>
        </DetailList>
      </Card>

      <Card className={fadeInClassName}>
        <h2>Access</h2>
        {user.expired && (
          <Notice>
            This account expired on {new Date(user.expiresAt!).toLocaleDateString()}, so none of this counts until
            it is renewed.
          </Notice>
        )}
        {canGrant ? (
          <CapabilityEditor userId={user.id} held={shownCapabilities} grants={user.grants} />
        ) : shownCapabilities.length > 0 ? (
          <CapabilityList held={shownCapabilities} />
        ) : (
          <p className="text-muted">No access yet.</p>
        )}
        {canGrant && <CapabilityHistory userId={user.id} />}
      </Card>
    </Page>
  )
}

function BackLink() {
  return (
    <Link
      to="/members"
      className="inline-grid size-8 place-items-center self-start text-muted hover:bg-surface-hover hover:text-ink"
      aria-label="Back to members"
      title="Back to members"
    >
      <ChevronLeftIcon />
    </Link>
  )
}

function MemberProfileSkeleton() {
  return (
    <Page>
      <BackLink />
      <SkeletonGroup label="Loading profile">
        <div className="flex flex-col gap-4">
          <Card>
            <div className="flex items-center gap-4">
              <Skeleton circle width={72} height={72} />
              <div className="flex min-w-0 flex-1 flex-col">
                <SkeletonLine width="11rem" height="1.25rem" className="h-[1.8rem]" />
                <SkeletonLine width="13rem" height="0.875rem" />
              </div>
            </div>
            <DetailList>
              {['8rem', '6rem', '5rem'].map((w, i) => (
                <div key={i} className="contents">
                  <dt>
                    <SkeletonLine width="3rem" height="0.875rem" />
                  </dt>
                  <dd>
                    <SkeletonLine width={w} height="0.875rem" />
                  </dd>
                </div>
              ))}
            </DetailList>
          </Card>
          <Card>
            <h2>Membership</h2>
            <DetailList>
              {['6rem', '8rem'].map((w, i) => (
                <div key={i} className="contents">
                  <dt>
                    <SkeletonLine width="3rem" height="0.875rem" />
                  </dt>
                  <dd>
                    <SkeletonLine width={w} height="0.875rem" />
                  </dd>
                </div>
              ))}
            </DetailList>
          </Card>
          <Card>
            <h2>Access</h2>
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

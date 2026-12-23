import { useQuery } from '@tanstack/react-query'
import { Link, Navigate, useParams } from 'react-router'
import { errorMessage, getUserOptions } from '../api/client'
import { CapabilityHistory } from '../CapabilityHistory'
import { CapabilityEditor, CapabilityList } from '../CapabilityList'
import { useAuth } from '../auth'
import { Avatar } from '../Avatar'
import { canGrantCapabilities, grantsIncludeAdmin, heldCapabilitiesFromGrants, holdsAnyCapability } from '../capabilities'
import { describeExpiry } from '../accountExpiry'
import { AccountExpiryEditor, RoleSelect } from '../Membership'
import { ROLE_LABELS } from '../roles'
import { SkeletonGroup, Skeleton } from '../Skeleton'
import { memberDisplayName } from '../names'
import { ChevronLeftIcon } from '../icons'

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
      <main className="page stack">
        <section className="card stack">
          <h1>Can't load this profile</h1>
          <p className="error">{errorMessage(query.error)}</p>
          <p>
            <Link to="/members">Back to members</Link>
          </p>
        </section>
      </main>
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
    <main key={user.id} className="page stack">
      <BackLink />
      <section className="card stack fade-in">
        <div className="profile-head">
          <Avatar name={name} size={72} />
          <div>
            <h1>{name}</h1>
            {user.email && <p className="muted">{user.email}</p>}
          </div>
        </div>
        <dl>
          {user.fullName && (
            <>
              <dt>Name</dt>
              <dd>{user.fullName}</dd>
            </>
          )}
          {user.nuid && (
            <>
              <dt>NUID</dt>
              <dd>{user.nuid}</dd>
            </>
          )}
          <dt>Joined</dt>
          <dd>{new Date(user.createdAt).toLocaleDateString()}</dd>
        </dl>
      </section>

      <section className="card stack fade-in">
        <h2>Membership</h2>
        <dl className="membership">
          <dt>Role</dt>
          <dd>{canEditRole ? <RoleSelect user={user} /> : ROLE_LABELS[user.role]}</dd>
          <dt>Expiry</dt>
          <dd>{canEditExpiry ? <AccountExpiryEditor user={user} /> : describeExpiry(user)}</dd>
        </dl>
      </section>

      <section className="card stack fade-in">
        <h2>Access</h2>
        {user.expired && (
          <p className="notice">
            This account expired on {new Date(user.expiresAt!).toLocaleDateString()}, so none of this counts until
            it is renewed.
          </p>
        )}
        {canGrant ? (
          <CapabilityEditor userId={user.id} held={shownCapabilities} grants={user.grants} />
        ) : shownCapabilities.length > 0 ? (
          <CapabilityList held={shownCapabilities} />
        ) : (
          <p className="muted">No access yet.</p>
        )}
        {canGrant && <CapabilityHistory userId={user.id} />}
      </section>
    </main>
  )
}

function BackLink() {
  return (
    <Link to="/members" className="back-link" aria-label="Back to members" title="Back to members">
      <ChevronLeftIcon />
    </Link>
  )
}

function MemberProfileSkeleton() {
  return (
    <main className="page stack">
      <BackLink />
      <SkeletonGroup label="Loading profile">
        <div className="stack">
          <section className="card stack">
            <div className="profile-head">
              <Skeleton circle width={72} height={72} />
              <div className="skeleton-text">
                <span className="skeleton-line" style={{ height: '1.8rem' }}>
                  <Skeleton width="11rem" height="1.25rem" />
                </span>
                <span className="skeleton-line">
                  <Skeleton width="13rem" height="0.875rem" />
                </span>
              </div>
            </div>
            <dl>
              {['8rem', '6rem', '5rem'].map((w, i) => (
                <div key={i} className="skeleton-dl-row">
                  <dt className="skeleton-line">
                    <Skeleton width="3rem" height="0.875rem" />
                  </dt>
                  <dd className="skeleton-line">
                    <Skeleton width={w} height="0.875rem" />
                  </dd>
                </div>
              ))}
            </dl>
          </section>
          <section className="card stack">
            <h2>Membership</h2>
            <dl>
              {['6rem', '8rem'].map((w, i) => (
                <div key={i} className="skeleton-dl-row">
                  <dt className="skeleton-line">
                    <Skeleton width="3rem" height="0.875rem" />
                  </dt>
                  <dd className="skeleton-line">
                    <Skeleton width={w} height="0.875rem" />
                  </dd>
                </div>
              ))}
            </dl>
          </section>
          <section className="card stack">
            <h2>Access</h2>
            <ul className="cap-list">
              {['9rem', '11rem'].map((w) => (
                <li key={w} className="cap">
                  <span className="skeleton-line">
                    <Skeleton width={w} height="0.875rem" />
                  </span>
                  <span className="skeleton-line small">
                    <Skeleton width="60%" height="0.75em" />
                  </span>
                </li>
              ))}
            </ul>
          </section>
        </div>
      </SkeletonGroup>
    </main>
  )
}

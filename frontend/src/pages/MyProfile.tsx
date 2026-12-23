import { useMutation } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { errorMessage, setPreferredNameMutation } from '../api/client'
import { CapabilityList } from '../CapabilityList'
import { useAuth } from '../auth'
import { Avatar } from '../Avatar'
import { currentUserDisplayName } from '../names'
import { ROLE_LABELS } from '../roles'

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
    <main className="page stack">
      <section className="card stack">
        <div className="profile-head">
          <Avatar name={name} src={avatarUrl} size={72} />
          <div>
            <h1>{name}</h1>
            <p className="muted">{user.email}</p>
          </div>
        </div>

        {profile ? (
          <dl>
            <dt>Name</dt>
            <dd>{profile.full_name}</dd>
            <dt>NUID</dt>
            <dd>{profile.nuid}</dd>
            <dt>Role</dt>
            <dd>{ROLE_LABELS[user.role]}</dd>
            {profile.major && (
              <>
                <dt>Major</dt>
                <dd>{profile.major}</dd>
              </>
            )}
            {profile.graduation_year ? (
              <>
                <dt>Graduation</dt>
                <dd>{profile.graduation_year}</dd>
              </>
            ) : null}
            {profile.github_username && (
              <>
                <dt>GitHub</dt>
                <dd>
                  <a href={`https://github.com/${encodeURIComponent(profile.github_username)}`}>
                    {profile.github_username}
                  </a>
                </dd>
              </>
            )}
          </dl>
        ) : (
          <p className="notice">
            Your portal profile isn't set up yet. <a href={config.portalUrl}>Finish it on the portal</a>.
          </p>
        )}

        {profile && (
          <p className="muted small">
            To change these details, edit your profile on <a href={config.portalUrl}>the Generate portal</a>.
          </p>
        )}
      </section>

      <section className="card stack">
        <h2>Preferred name</h2>
        <form className="row" onSubmit={submit}>
          <input
            value={preferred}
            onChange={(e) => setDraft(e.target.value)}
            placeholder={profile?.full_name || 'What should we call you?'}
            maxLength={100}
            aria-label="Preferred name"
          />
          <button
            type="submit"
            aria-busy={save.isPending || undefined}
            disabled={save.isPending || preferred.trim() === (user.preferredName ?? '')}
          >
            Save
          </button>
        </form>
        {save.error && <p className="error">{errorMessage(save.error)}</p>}
        <p className="muted small">Shown instead of your portal name in this app. Leave empty to use your portal name.</p>
      </section>

      <section className="card stack">
        <h2>Access</h2>
        {user.expired ? (
          <p className="notice">
            Your account expired on {new Date(user.expiresAt!).toLocaleDateString()}, so it has no access. Ask an
            admin to renew it.
          </p>
        ) : (
          user.expiresAt && (
            <p className="muted small">Your account expires on {new Date(user.expiresAt).toLocaleDateString()}.</p>
          )
        )}
        {user.capabilities.length > 0 ? (
          <CapabilityList held={user.capabilities} />
        ) : (
          !user.expired && <p className="muted">No access yet.</p>
        )}
      </section>
    </main>
  )
}

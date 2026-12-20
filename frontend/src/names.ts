import type { CurrentUser } from './api/client'

export function currentUserDisplayName(user: CurrentUser) {
  return user.preferredName || user.profile?.full_name || user.email
}

export function memberDisplayName(user: { preferredName?: string; fullName?: string; email?: string; id: number }) {
  return user.preferredName || user.fullName || user.email || `User ${user.id}`
}

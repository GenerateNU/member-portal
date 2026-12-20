import type { CurrentUser } from './api/client'

export function displayName(user: CurrentUser) {
  return user.preferredName || user.profile?.full_name || user.email
}

export function userName(user: { preferredName?: string; fullName?: string; email?: string; id: number }) {
  return user.preferredName || user.fullName || user.email || `User ${user.id}`
}

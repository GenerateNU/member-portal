import type { User } from './api/client'
import { grantsIncludeAdmin } from './capabilities'

export function describeExpiry(user: Pick<User, 'expiresAt' | 'expired' | 'grants'>) {
  if (grantsIncludeAdmin(user.grants)) return "Never expires: admin accounts don't expire."
  if (!user.expiresAt) return 'Never expires.'
  const day = new Date(user.expiresAt).toLocaleDateString()
  return user.expired ? `Expired on ${day}.` : `Expires on ${day}.`
}

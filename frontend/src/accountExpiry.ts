import type { User } from './api/client'

export function describeExpiry(user: Pick<User, 'expiresAt' | 'expired' | 'alwaysAdmin'>) {
  if (user.alwaysAdmin) return 'Never expires: this account is always an admin.'
  if (!user.expiresAt) return 'Never expires.'
  const day = new Date(user.expiresAt).toLocaleDateString()
  return user.expired ? `Expired on ${day}.` : `Expires on ${day}.`
}

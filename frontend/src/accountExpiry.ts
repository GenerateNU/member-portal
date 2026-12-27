import type { User } from './api/client'
import { formatDate } from './dates'

export function describeExpiry(user: Pick<User, 'expiresAt' | 'expired' | 'alwaysAdmin'>) {
  if (user.alwaysAdmin) return 'Never expires: this account is always an admin.'
  if (!user.expiresAt) return 'Never expires.'
  const day = formatDate(user.expiresAt)
  return user.expired ? `Expired on ${day}.` : `Expires on ${day}.`
}

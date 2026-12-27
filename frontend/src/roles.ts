import type { CurrentUser, User } from './api/client'
import { holdsAnyCapability } from './capabilities'

export type Role = User['role']

/** The order matters: it ranks the roles, lowest first, and must match Ranked in api/internal/role/role.go. */
export const ROLE_LABELS: Record<Role, string> = {
  member: 'Member',
  lead: 'Lead',
  chief: 'Chief',
  director: 'Director',
  executive_director: 'Executive Director',
}

export const ROLES_IN_RANK_ORDER = Object.keys(ROLE_LABELS) as Role[]

/** The roles of the members someone may edit, which are also the roles they may give: none above their own. */
export function rolesEditableBy(user: CurrentUser): Role[] {
  if (holdsAnyCapability(user, 'access_admin')) return ROLES_IN_RANK_ORDER
  return ROLES_IN_RANK_ORDER.slice(0, ROLES_IN_RANK_ORDER.indexOf(user.role) + 1)
}

/** Chiefs and above see all members, create teams, and set branches and teams. */
export function isChiefOrAbove(user: CurrentUser) {
  return holdsAnyCapability(user, 'access_admin') || (!user.expired && rolesEditableBy(user).includes('chief'))
}

import type { User } from './api/client'

export type Role = User['role']

export const ROLE_LABELS: Record<Role, string> = {
  member: 'Member',
  lead: 'Lead',
  chief: 'Chief',
  director: 'Director',
  executive_director: 'Executive Director',
}

export const ROLES_IN_RANK_ORDER = Object.keys(ROLE_LABELS) as Role[]

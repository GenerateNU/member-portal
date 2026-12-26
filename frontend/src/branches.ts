import type { User } from './api/client'

export type Branch = NonNullable<User['branch']>

export const BRANCH_LABELS: Record<Branch, string> = {
  hardware: 'Hardware',
  software: 'Software',
  data: 'Data',
  games: 'Games',
  management: 'Management',
}

export const BRANCHES = Object.keys(BRANCH_LABELS) as Branch[]

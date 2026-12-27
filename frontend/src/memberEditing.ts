import type { CurrentUser, User } from './api/client'
import { BRANCHES, type Branch } from './branches'
import { canManageBranches, canManageUsers, holdsAnyCapability } from './capabilities'
import { isChiefOrAbove, rolesEditableBy } from './roles'

/** Only they see expired accounts, NUIDs and grants. */
export function managesMembers(me: CurrentUser) {
  return canManageUsers(me) || isChiefOrAbove(me)
}

export function canViewMembers(me: CurrentUser) {
  return holdsAnyCapability(me, 'view_members') || managesMembers(me)
}

/** Admins, which includes executive directors. Everyone else can only edit members of their own branch. */
export function canEditEveryBranch(me: CurrentUser) {
  return holdsAnyCapability(me, 'access_admin')
}

const isInMyBranch = (me: CurrentUser, user: User) => me.branch !== undefined && me.branch === user.branch

/** Why someone can't edit another member at all, whatever capabilities they hold. Undefined if they can. */
export function whyCannotEdit(me: CurrentUser, user: User): string | undefined {
  if (!rolesEditableBy(me).includes(user.role))
    return "You can't edit this member because their role ranks above yours."
  if (canEditEveryBranch(me) || isInMyBranch(me, user)) return undefined
  if (!me.branch) return "You can't edit members until an executive director or admin gives you a branch."
  if (!user.branch && canManageBranches(me)) return 'This member has no branch. Add them to yours to edit them.'
  return 'You can only edit members of your own branch.'
}

/** The branches someone may put another member in. Empty if they can't change that member's branch. */
export function assignableBranches(me: CurrentUser, user: User): Branch[] {
  if (!canManageBranches(me) || !rolesEditableBy(me).includes(user.role)) return []
  if (canEditEveryBranch(me)) return BRANCHES
  return me.branch && (!user.branch || isInMyBranch(me, user)) ? [me.branch] : []
}

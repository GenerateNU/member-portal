import type { CurrentUser, User } from './api/client'
import { canManageBranches, holdsAnyCapability } from './capabilities'
import { rolesEditableBy } from './roles'

/** Everyone else can only edit members of their own branch. */
export function canEditEveryBranch(me: CurrentUser) {
  return holdsAnyCapability(me, 'access_admin', 'edit_all_branches')
}

const isInMyBranch = (me: CurrentUser, user: User) => me.branch !== undefined && me.branch === user.branch

/** Why someone can't edit another member at all, whatever capabilities they hold. Undefined if they can. */
export function whyCannotEdit(me: CurrentUser, user: User): string | undefined {
  if (!rolesEditableBy(me).includes(user.role))
    return "You can't edit this member because their role ranks above yours."
  if (canEditEveryBranch(me) || isInMyBranch(me, user)) return undefined
  if (!me.branch) return "You can't edit members until you are given a branch."
  if (!user.branch && canManageBranches(me)) return 'This member has no branch. Add them to yours to edit them.'
  return 'You can only edit members of your own branch.'
}

/** Without canEditEveryBranch, the only branch they can be put in is my own. */
export function canChangeBranchOf(me: CurrentUser, user: User) {
  if (!canManageBranches(me) || !rolesEditableBy(me).includes(user.role)) return false
  return canEditEveryBranch(me) || (me.branch !== undefined && (!user.branch || isInMyBranch(me, user)))
}

import type { LinkProps } from 'react-router'
import { twMerge } from 'tailwind-merge'
import type { User } from './api/client'
import { Avatar } from './Avatar'
import { MemberLink } from './MemberLink'
import { memberDisplayName } from './names'
import { ROLE_LABELS } from './roles'

/** A member's avatar and name, linking to their profile. Any children go at the end of the row. */
export function MemberRow({
  user,
  isMe,
  avatarSize,
  showRole,
  showEmail,
  className,
  children,
  ...props
}: Omit<LinkProps, 'to'> & {
  user: User
  isMe: boolean
  avatarSize: number
  showRole?: boolean
  /** Has no effect when the email already stands in for a missing name. */
  showEmail?: boolean
}) {
  const name = memberDisplayName(user)
  const labels = [showRole && ROLE_LABELS[user.role], showEmail && user.email !== name && user.email].filter(Boolean)
  return (
    <MemberLink
      userId={user.id}
      isMe={isMe}
      className={twMerge('flex items-center gap-3 hover:bg-gray-100', className)}
      {...props}
    >
      <Avatar name={name} size={avatarSize} />
      <span className="flex min-w-0 flex-1 flex-col leading-[1.3]">
        <span className="truncate font-semibold" title={name}>
          {name}
          {isMe && <span className="text-sm/[1.3] text-gray-500"> (you)</span>}
        </span>
        {labels.length > 0 && <span className="text-sm/[1.3] text-gray-500">{labels.join(' · ')}</span>}
      </span>
      {children}
    </MemberLink>
  )
}

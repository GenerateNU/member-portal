import type { LinkProps } from 'react-router'
import { twMerge } from 'tailwind-merge'
import type { User } from './api/client'
import { Avatar } from './Avatar'
import { formatDate } from './dates'
import { MemberLink } from './MemberLink'
import { memberDisplayName } from './names'
import { ROLE_LABELS } from './roles'
import { Chip } from './ui/Chip'

/** A member's avatar and name, linking to their profile. */
export function MemberRow({
  user,
  isMe,
  avatarSize,
  showRole,
  showEmail,
  showExpiry,
  className,
  ...props
}: Omit<LinkProps, 'to' | 'children'> & {
  user: Pick<User, 'id' | 'email' | 'fullName' | 'preferredName' | 'role'> &
    Partial<Pick<User, 'expiresAt' | 'expired'>>
  isMe: boolean
  avatarSize: number
  showRole?: boolean
  /** Has no effect when the email already stands in for a missing name. */
  showEmail?: boolean
  /** Has no effect when the account never expires. */
  showExpiry?: boolean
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
      {showExpiry &&
        user.expiresAt &&
        (user.expired ? (
          <Chip tone="highlight">Expired</Chip>
        ) : (
          <Chip title="When this account stops holding capabilities">Expires {formatDate(user.expiresAt)}</Chip>
        ))}
    </MemberLink>
  )
}

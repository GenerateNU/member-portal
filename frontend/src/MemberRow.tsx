import type { ReactNode } from 'react'
import type { LinkProps } from 'react-router'
import { twMerge } from 'tailwind-merge'
import type { User } from './api/client'
import { Avatar } from './Avatar'
import { MemberLink } from './MemberLink'
import { memberDisplayName } from './names'

/** A member's avatar and name, linking to their profile. Any children go at the end of the row. */
export function MemberRow({
  user,
  isMe,
  avatarSize,
  detail,
  className,
  children,
  ...props
}: Omit<LinkProps, 'to'> & {
  user: User
  isMe: boolean
  avatarSize: number
  /** Shown under the name. */
  detail?: ReactNode
}) {
  const name = memberDisplayName(user)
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
        {detail && <span className="text-sm/[1.3] text-gray-500">{detail}</span>}
      </span>
      {children}
    </MemberLink>
  )
}

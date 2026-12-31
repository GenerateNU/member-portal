import { Link, type LinkProps } from 'react-router'

/** Links to a member's profile, or to your own profile page when the member is you. */
export function MemberLink({ userId, isMe, ...props }: Omit<LinkProps, 'to'> & { userId: string; isMe: boolean }) {
  return <Link to={isMe ? '/profile' : `/profile/${userId}`} {...props} />
}

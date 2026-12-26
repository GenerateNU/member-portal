import { Avatar } from './Avatar'
import { PageHeading } from './ui/Heading'
import { MutedText } from './ui/MutedText'

export function ProfileHeader({ name, email, avatarUrl }: { name: string; email?: string; avatarUrl?: string }) {
  return (
    <div className="flex items-center gap-4">
      <Avatar name={name} src={avatarUrl} size={72} />
      <div>
        <PageHeading>{name}</PageHeading>
        {email && <MutedText>{email}</MutedText>}
      </div>
    </div>
  )
}

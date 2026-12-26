import { Link, type LinkProps } from 'react-router'
import { ChevronLeftIcon } from './icons'

type BackButtonProps = Omit<LinkProps, 'children' | 'className' | 'aria-label' | 'title'> & {
  label: string
}

export function BackButton({ label, ...props }: BackButtonProps) {
  return (
    <Link className="back-link" aria-label={label} title={label} {...props}>
      <ChevronLeftIcon />
    </Link>
  )
}

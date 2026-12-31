import { ChevronLeftIcon } from 'lucide-react'
import { Link, type LinkProps } from 'react-router'
import { twMerge } from 'tailwind-merge'

type BackButtonProps = Omit<LinkProps, 'children' | 'aria-label' | 'title'> & {
  label: string
}

export function BackButton({ label, className, ...props }: BackButtonProps) {
  return (
    <Link
      className={twMerge(
        'inline-grid size-8 place-items-center self-start text-gray-500 hover:bg-gray-100 hover:text-ink',
        className,
      )}
      aria-label={label}
      title={label}
      {...props}
    >
      <ChevronLeftIcon />
    </Link>
  )
}

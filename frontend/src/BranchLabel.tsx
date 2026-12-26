import { BRANCH_LABELS, type Branch } from './branches'

const squareClassNames: Record<Branch, string> = {
  hardware: 'bg-red-500',
  software: 'bg-blue',
  data: 'bg-green-500',
  games: 'bg-yellow',
  management: 'bg-purple-500',
}

export function BranchSquare({ branch }: { branch: Branch }) {
  return <span aria-hidden="true" className={`mr-2 inline-block size-3 ${squareClassNames[branch]}`} />
}

export function BranchLabel({ branch }: { branch?: Branch }) {
  if (!branch) return 'None'
  return (
    <>
      <BranchSquare branch={branch} />
      {BRANCH_LABELS[branch]}
    </>
  )
}

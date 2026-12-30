import { useBranches } from './branches'

export function BranchSquare({ color }: { color: string }) {
  return <span aria-hidden="true" className="mr-2 inline-block size-3" style={{ backgroundColor: color }} />
}

export function BranchLabel({ branchId }: { branchId?: string }) {
  const branches = useBranches()
  if (!branchId) return 'None'
  if (branches.isPending) return null
  const branch = branches.data?.find((b) => b.id === branchId)
  if (!branch) return branchId
  return (
    <>
      <BranchSquare color={branch.color} />
      {branch.name}
    </>
  )
}

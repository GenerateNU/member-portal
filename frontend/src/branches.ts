import { useQuery } from '@tanstack/react-query'
import { listBranchesOptions } from './api/client'

export const useBranches = () => useQuery({ ...listBranchesOptions(), staleTime: Infinity })

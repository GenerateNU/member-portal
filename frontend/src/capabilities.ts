import { useQuery } from '@tanstack/react-query'
import { listCapabilitiesOptions, type CurrentUser, type Def, type Grant, type Held } from './api/client'

export type Capability = Held['capability']
export type Modifier = Held['modifiers'][number]

export function label(name: string) {
  const words = name.replaceAll('_', ' ')
  return words.charAt(0).toUpperCase() + words.slice(1)
}

export const catalogOptions = () => ({ ...listCapabilitiesOptions(), staleTime: Infinity })

export function useCatalog() {
  const { data, isPending } = useQuery(catalogOptions())
  return {
    isPending,
    def: (c: Capability): Def | undefined => data?.find((d) => d.name === c),
    describeModifier: (c: Capability, m: Modifier) =>
      data?.find((d) => d.name === c)?.modifiers.find((md) => md.name === m)?.description,
  }
}

export function groupGrants(grants: Grant[]): Held[] {
  return grants
    .filter((g) => !g.modifier)
    .map((g) => ({
      capability: g.capability,
      modifiers: grants.filter((m) => m.capability === g.capability && m.modifier).map((m) => m.modifier!),
    }))
}

export function canManageUsers(user: CurrentUser) {
  return user.capabilities.some((c) => c.capability === 'access_admin' || c.capability === 'edit_capabilities')
}

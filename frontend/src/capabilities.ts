import { useQuery } from '@tanstack/react-query'
import { listCapabilitiesOptions, type CurrentUser, type CapabilityDefinition, type Grant, type HeldCapability } from './api/client'

export type Capability = HeldCapability['capability']
export type Modifier = HeldCapability['modifiers'][number]

export function humanizeName(name: string) {
  const words = name.replaceAll('_', ' ')
  return words.charAt(0).toUpperCase() + words.slice(1)
}

export const capabilityCatalogOptions = () => ({ ...listCapabilitiesOptions(), staleTime: Infinity })

export function useCapabilityCatalog() {
  const { data, isPending } = useQuery(capabilityCatalogOptions())
  return {
    isPending,
    definitions: data ?? [],
    definitionOf: (c: Capability): CapabilityDefinition | undefined => data?.find((d) => d.name === c),
    describeModifier: (c: Capability, m: Modifier) =>
      data?.find((d) => d.name === c)?.modifiers.find((md) => md.name === m)?.description,
  }
}

export function heldCapabilitiesFromGrants(grants: Grant[]): HeldCapability[] {
  return grants
    .filter((g) => !g.modifier)
    .map((g) => ({
      capability: g.capability,
      modifiers: grants.filter((m) => m.capability === g.capability && m.modifier).map((m) => m.modifier!),
    }))
}

export function holdsAnyCapability(user: CurrentUser, ...capabilities: Capability[]) {
  return user.capabilities.some((c) => capabilities.includes(c.capability))
}

export function canManageUsers(user: CurrentUser) {
  return holdsAnyCapability(user, 'access_admin', 'grant_any_capability', 'edit_account_expiry', 'edit_roles')
}

export function canGrantCapabilities(user: CurrentUser) {
  return holdsAnyCapability(user, 'access_admin', 'grant_any_capability')
}

export const ADMIN_CAPABILITIES: Capability[] = ['access_admin', 'grant_any_capability']

export function grantsIncludeAdmin(grants: Grant[]) {
  return grants.some((g) => !g.modifier && ADMIN_CAPABILITIES.includes(g.capability))
}

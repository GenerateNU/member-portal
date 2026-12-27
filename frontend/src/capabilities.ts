import { useQuery } from '@tanstack/react-query'
import {
  listCapabilitiesOptions,
  type CurrentUser,
  type CapabilityDefinition,
  type Grant,
  type HeldCapability,
} from './api/client'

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

/** Only they see NUIDs and grants. */
export function canManageUsers(user: CurrentUser) {
  return holdsAnyCapability(
    user,
    'access_admin',
    'grant_any_capability',
    'edit_account_expiry',
    'edit_roles',
    'manage_branches',
    'manage_teams',
  )
}

export function canManageBranches(user: CurrentUser) {
  return holdsAnyCapability(user, 'access_admin', 'manage_branches')
}

export function canManageTeams(user: CurrentUser) {
  return holdsAnyCapability(user, 'access_admin', 'manage_teams')
}

export function canGrantCapabilities(user: CurrentUser) {
  return holdsAnyCapability(user, 'access_admin', 'grant_any_capability')
}

export function canRequestFunds(user: CurrentUser) {
  return holdsAnyCapability(user, 'request_funds')
}

export function canViewFinance(user: CurrentUser) {
  return holdsAnyCapability(user, 'finance_dashboard')
}

export function holdsModifier(user: CurrentUser, capability: Capability, modifier: Modifier) {
  return user.capabilities.some((c) => c.capability === capability && c.modifiers.includes(modifier))
}

export function canViewAllOrders(user: CurrentUser) {
  return canViewFinance(user) || holdsModifier(user, 'request_funds', 'view_all_orders')
}

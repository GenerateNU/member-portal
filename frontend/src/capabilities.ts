import { useQuery } from '@tanstack/react-query'
import { listCapabilitiesOptions, type CapabilityDefinition, type HeldCapability } from './api/client'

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
    definitionOf: (c: Capability): CapabilityDefinition | undefined => data?.find((d) => d.name === c),
    describeModifier: (c: Capability, m: Modifier) =>
      data?.find((d) => d.name === c)?.modifiers.find((md) => md.name === m)?.description,
  }
}

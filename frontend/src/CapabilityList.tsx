import type { ReactNode } from 'react'
import type { HeldCapability } from './api/client'
import { humanizeName, useCapabilityCatalog, type Capability, type Modifier } from './capabilities'
import { Skeleton } from './Skeleton'

export function CapabilityList({ held }: { held: HeldCapability[] }) {
  return (
    <ul className="cap-list">
      {held.map((h) => (
        <li key={h.capability} className="cap fade-in">
          <CapabilityHead capability={h.capability} />
          {h.modifiers.length > 0 && <ModifierChips capability={h.capability} modifiers={h.modifiers} />}
        </li>
      ))}
    </ul>
  )
}

function CapabilityHead({ capability, children }: { capability: Capability; children?: ReactNode }) {
  return (
    <div className="cap-head">
      <div className="cap-text">
        <p className="cap-name">{humanizeName(capability)}</p>
        <Description capability={capability} />
      </div>
      {children}
    </div>
  )
}

function Description({ capability }: { capability: Capability }) {
  const catalog = useCapabilityCatalog()
  const description = catalog.definitionOf(capability)?.description
  if (description) return <p className="muted small">{description}</p>
  if (!catalog.isPending) return null
  return (
    <span className="skeleton-line small">
      <Skeleton width="60%" height="0.75em" />
    </span>
  )
}

function ModifierChips({ capability, modifiers }: { capability: Capability; modifiers: Modifier[] }) {
  const catalog = useCapabilityCatalog()
  return (
    <ul className="chips" aria-label={`${humanizeName(capability)} modifiers`}>
      {modifiers.map((m) => (
        <li key={m} className="chip" title={catalog.describeModifier(capability, m)}>
          {humanizeName(m)}
        </li>
      ))}
    </ul>
  )
}

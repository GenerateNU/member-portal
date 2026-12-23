import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useEffect, useId, useRef, useState, type FormEvent, type ReactNode } from 'react'
import {
  errorMessage,
  getUserQueryKey,
  listCapabilityHistoryInfiniteQueryKey,
  listUsersQueryKey,
  revokeCapabilityMutation,
  setCapabilityMutation,
  type CapabilityDefinition,
  type Grant,
  type HeldCapability,
} from './api/client'
import { humanizeName, useCapabilityCatalog, type Capability, type Modifier } from './capabilities'
import { PlusIcon } from './icons'
import { MultiSelect } from './MultiSelect'
import { Skeleton, SkeletonLine } from './Skeleton'
import { Button } from './ui/Button'
import { Chip } from './ui/Chip'
import { Select } from './ui/FormControls'

export const capabilityListClassName = 'border-t border-line'
export const capabilityRowClassName = 'flex flex-col gap-2 border-b border-line py-3.5'

export function CapabilityList({ held }: { held: HeldCapability[] }) {
  return (
    <ul className={capabilityListClassName}>
      {held.map((h) => (
        <li key={h.capability} className={`${capabilityRowClassName} animate-fade-in motion-reduce:animate-none`}>
          <CapabilityHead capability={h.capability} />
          {h.modifiers.length > 0 && <ModifierChips capability={h.capability} modifiers={h.modifiers} />}
        </li>
      ))}
    </ul>
  )
}

type PendingChange = { kind: 'save'; modifiers: Modifier[] } | { kind: 'remove' } | { kind: 'add' }

type EditorProps = {
  userId: number
  held: HeldCapability[]
  grants: Grant[]
}

export function CapabilityEditor({ userId, held, grants }: EditorProps) {
  const catalog = useCapabilityCatalog()
  const queryClient = useQueryClient()
  const setCapability = useMutation(setCapabilityMutation())
  const revokeCapability = useMutation(revokeCapabilityMutation())
  const [pending, setPending] = useState<Partial<Record<Capability, PendingChange>>>({})
  const [error, setError] = useState<unknown>(null)

  async function applyChange(c: Capability, p: PendingChange, change: () => Promise<unknown>) {
    setPending((prev) => ({ ...prev, [c]: p }))
    setError(null)
    try {
      await change()
      void queryClient.invalidateQueries({ queryKey: listUsersQueryKey() })
      void queryClient.invalidateQueries({ queryKey: listCapabilityHistoryInfiniteQueryKey({ path: { userId } }) })
      // Refetch (rather than use the response) so concurrent edits to other rows can't overwrite each other.
      await queryClient.invalidateQueries({ queryKey: getUserQueryKey({ path: { userId } }) })
    } catch (e) {
      setError(e)
    } finally {
      setPending((prev) => {
        const next = { ...prev }
        delete next[c]
        return next
      })
    }
  }

  const save = (c: Capability, modifiers: Modifier[], kind: 'save' | 'add' = 'save') =>
    applyChange(c, kind === 'add' ? { kind } : { kind, modifiers }, () =>
      setCapability.mutateAsync({ path: { userId, capability: c }, body: { modifiers } }),
    )
  const remove = (c: Capability) =>
    applyChange(c, { kind: 'remove' }, () => revokeCapability.mutateAsync({ path: { userId }, query: { capability: c } }))

  const addable = catalog.definitions.filter((d) => !held.some((h) => h.capability === d.name))
  const adding = addable.find((a) => pending[a.name]?.kind === 'add')?.name

  return (
    <div className="flex flex-col gap-4">
      {held.length === 0 ? (
        <p className="text-muted">No access yet.</p>
      ) : (
        <ul className={capabilityListClassName}>
          {held.map((h) => {
            const granted = grants.some((g) => g.capability === h.capability && !g.modifier)
            const allMods = catalog.definitionOf(h.capability)?.modifiers
            const p = pending[h.capability]
            const displayedModifiers = p?.kind === 'save' ? p.modifiers : h.modifiers
            return (
              <li
                key={h.capability}
                className={`${capabilityRowClassName} animate-fade-in transition-opacity duration-150 data-removing:opacity-50 motion-reduce:animate-none`}
                data-removing={p?.kind === 'remove' || undefined}
              >
                <CapabilityHead capability={h.capability}>
                  {granted && (
                    <Button
                      variant="secondary"
                      size="small"
                      busy={p?.kind === 'remove'}
                      disabled={!!p}
                      onClick={() => void remove(h.capability)}
                    >
                      Remove
                    </Button>
                  )}
                </CapabilityHead>
                {!allMods && catalog.isPending ? (
                  // Whether there are modifiers to pick isn't known until the catalog loads.
                  <Skeleton height="2.625rem" />
                ) : allMods && allMods.length > 0 ? (
                  <MultiSelect
                    label={`${humanizeName(h.capability)} modifiers`}
                    placeholder="No modifiers"
                    pending={p?.kind === 'save'}
                    disabled={p?.kind === 'remove'}
                    value={displayedModifiers}
                    options={allMods.map((m) => ({
                      value: m.name,
                      label: humanizeName(m.name),
                      description: m.description,
                    }))}
                    onChange={(mods) => void save(h.capability, mods)}
                  />
                ) : (
                  h.modifiers.length > 0 && <ModifierChips capability={h.capability} modifiers={h.modifiers} />
                )}
              </li>
            )
          })}
        </ul>
      )}

      {addable.length > 0 ? (
        <AddCapability
          key={addable.map((a) => a.name).join()}
          options={addable}
          adding={adding}
          onAdd={(c, mods) => void save(c, mods, 'add')}
        />
      ) : (
        !catalog.isPending && <p className="text-sm text-muted">They already hold every capability.</p>
      )}
      {error ? (
        <p className="text-sm text-danger" role="alert">
          {errorMessage(error)}
        </p>
      ) : null}
    </div>
  )
}

function AddCapability({
  options,
  adding,
  onAdd,
}: {
  options: CapabilityDefinition[]
  adding?: Capability
  onAdd: (c: Capability, modifiers: Modifier[]) => void
}) {
  const [open, setOpen] = useState(false)
  const [capability, setCapability] = useState<Capability>(options[0]!.name)
  const [modifiers, setModifiers] = useState<Modifier[]>([])
  const choice = options.find((o) => o.name === capability)!
  const busy = adding !== undefined
  const bodyId = useId()
  const select = useRef<HTMLSelectElement>(null)

  useEffect(() => {
    if (open) select.current?.focus({ preventScroll: true })
  }, [open])

  function submit(e: FormEvent) {
    e.preventDefault()
    if (!busy) onAdd(capability, modifiers)
  }

  return (
    <div className="group/add" data-open={open || undefined}>
      <button
        type="button"
        className="inline-flex items-center gap-1.5 py-1 font-mono text-sm leading-[1.3] font-bold text-muted transition-colors duration-120 group-data-open/add:text-ink not-disabled:hover:text-ink"
        aria-expanded={open}
        aria-controls={bodyId}
        disabled={busy}
        onClick={() => setOpen((o) => !o)}
      >
        <PlusIcon
          width={16}
          height={16}
          className="flex-none transition-[rotate] duration-240 ease-snappy group-data-open/add:rotate-45"
        />
        Add a capability
      </button>
      <div
        className="grid grid-rows-[0fr] transition-[grid-template-rows] duration-240 ease-snappy group-data-open/add:grid-rows-[1fr]"
        id={bodyId}
        inert={!open}
      >
        {/* Clip while it moves; once open, let the modifiers dropdown hang past the edge. */}
        <form
          className="flex min-h-0 flex-col gap-2 overflow-hidden opacity-0 transition-[opacity,padding] duration-240 ease-snappy group-data-open/add:animate-unclip group-data-open/add:pt-2 group-data-open/add:opacity-100"
          onSubmit={submit}
        >
          <div className="flex flex-wrap gap-2">
            <Select
              className="grow basis-48"
              ref={select}
              aria-label="Capability"
              value={capability}
              disabled={busy}
              onChange={(e) => {
                setCapability(e.target.value as Capability)
                setModifiers([])
              }}
            >
              {options.map((o) => (
                <option key={o.name} value={o.name}>
                  {humanizeName(o.name)}
                </option>
              ))}
            </Select>
            {choice.modifiers.length > 0 && (
              <MultiSelect
                className="grow basis-48"
                label={`${humanizeName(capability)} modifiers`}
                placeholder="No modifiers"
                value={modifiers}
                onChange={setModifiers}
                disabled={busy}
                options={choice.modifiers.map((m) => ({
                  value: m.name,
                  label: humanizeName(m.name),
                  description: m.description,
                }))}
              />
            )}
            <Button type="submit" busy={busy}>
              Add
            </Button>
          </div>
          <Description capability={capability} />
        </form>
      </div>
    </div>
  )
}

function CapabilityHead({ capability, children }: { capability: Capability; children?: ReactNode }) {
  return (
    <div className="flex items-start justify-between gap-4">
      <div className="min-w-0 flex-1">
        <p className="font-semibold">{humanizeName(capability)}</p>
        <Description capability={capability} />
      </div>
      {children}
    </div>
  )
}

function Description({ capability }: { capability: Capability }) {
  const catalog = useCapabilityCatalog()
  const description = catalog.definitionOf(capability)?.description
  if (description) return <p className="text-sm text-muted">{description}</p>
  if (!catalog.isPending) return null
  return <SkeletonLine width="60%" height="0.75em" className="text-sm" />
}

function ModifierChips({ capability, modifiers }: { capability: Capability; modifiers: Modifier[] }) {
  const catalog = useCapabilityCatalog()
  return (
    <ul className="flex flex-wrap gap-1.5" aria-label={`${humanizeName(capability)} modifiers`}>
      {modifiers.map((m) => (
        <li key={m}>
          <Chip title={catalog.describeModifier(capability, m)}>{humanizeName(m)}</Chip>
        </li>
      ))}
    </ul>
  )
}

import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useEffect, useId, useRef, useState, type FormEvent, type ReactNode } from 'react'
import {
  errorMessage,
  getUserQueryKey,
  listUsersQueryKey,
  revokeCapabilityMutation,
  setCapabilityMutation,
  type Grant,
  type Held,
} from './api/client'
import { label, useCatalog, type Capability, type Modifier } from './capabilities'
import { PlusIcon } from './icons'
import { MultiSelect } from './MultiSelect'
import { Skeleton } from './Skeleton'

export function AccessList({ held }: { held: Held[] }) {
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

type Pending = { kind: 'save'; modifiers: Modifier[] } | { kind: 'remove' } | { kind: 'add' }

type EditorProps = {
  userId: number
  held: Held[]
  grants: Grant[]
  grantable: Held[]
}

export function AccessEditor({ userId, held, grants, grantable }: EditorProps) {
  const catalog = useCatalog()
  const queryClient = useQueryClient()
  const set = useMutation(setCapabilityMutation())
  const revoke = useMutation(revokeCapabilityMutation())
  const [pending, setPending] = useState<Partial<Record<Capability, Pending>>>({})
  const [error, setError] = useState<unknown>(null)

  async function run(c: Capability, p: Pending, change: () => Promise<unknown>) {
    setPending((prev) => ({ ...prev, [c]: p }))
    setError(null)
    try {
      await change()
      void queryClient.invalidateQueries({ queryKey: listUsersQueryKey() })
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
    run(c, kind === 'add' ? { kind } : { kind, modifiers }, () =>
      set.mutateAsync({ path: { userId, capability: c }, body: { modifiers } }),
    )
  const remove = (c: Capability) =>
    run(c, { kind: 'remove' }, () => revoke.mutateAsync({ path: { userId }, query: { capability: c } }))

  const grantableMods = (c: Capability) => grantable.find((g) => g.capability === c)?.modifiers
  const addable = grantable.filter((g) => !held.some((h) => h.capability === g.capability))
  const adding = addable.find((a) => pending[a.capability]?.kind === 'add')?.capability

  return (
    <div className="stack">
      {held.length === 0 ? (
        <p className="muted">No access yet.</p>
      ) : (
        <ul className="cap-list">
          {held.map((h) => {
            const mine = grantableMods(h.capability)
            const granted = grants.some((g) => g.capability === h.capability && !g.modifier)
            const allMods = catalog.def(h.capability)?.modifiers
            const p = pending[h.capability]
            const shown = p?.kind === 'save' ? p.modifiers : h.modifiers
            return (
              <li key={h.capability} className="cap fade-in" data-removing={p?.kind === 'remove' || undefined}>
                <CapabilityHead capability={h.capability}>
                  {mine && granted && (
                    <button
                      type="button"
                      className="secondary compact"
                      aria-busy={p?.kind === 'remove' || undefined}
                      disabled={!!p}
                      onClick={() => void remove(h.capability)}
                    >
                      Remove
                    </button>
                  )}
                </CapabilityHead>
                {mine && !allMods && catalog.isPending ? (
                  // Whether there are modifiers to pick isn't known until the catalog loads.
                  <Skeleton height="2.625rem" />
                ) : mine && allMods && allMods.length > 0 ? (
                  <MultiSelect
                    label={`${label(h.capability)} modifiers`}
                    placeholder="No modifiers"
                    pending={p?.kind === 'save'}
                    disabled={p?.kind === 'remove'}
                    value={shown}
                    options={allMods.map((m) => ({
                      value: m.name,
                      label: label(m.name),
                      description: m.description,
                      disabled: !mine.includes(m.name),
                    }))}
                    // The API leaves modifiers the viewer can't grant alone, so send only theirs.
                    onChange={(mods) =>
                      void save(
                        h.capability,
                        mods.filter((m) => mine.includes(m)),
                      )
                    }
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
          key={addable.map((a) => a.capability).join()}
          options={addable}
          adding={adding}
          onAdd={(c, mods) => void save(c, mods, 'add')}
        />
      ) : (
        grantable.length > 0 && <p className="muted small">They already hold everything you can grant.</p>
      )}
      {error ? (
        <p className="error" role="alert">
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
  options: Held[]
  adding?: Capability
  onAdd: (c: Capability, modifiers: Modifier[]) => void
}) {
  const catalog = useCatalog()
  const [open, setOpen] = useState(false)
  const [capability, setCapability] = useState<Capability>(options[0]!.capability)
  const [modifiers, setModifiers] = useState<Modifier[]>([])
  const choice = options.find((o) => o.capability === capability)!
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
    <div className="cap-add" data-open={open || undefined}>
      <button
        type="button"
        className="cap-add-toggle"
        aria-expanded={open}
        aria-controls={bodyId}
        disabled={busy}
        onClick={() => setOpen((o) => !o)}
      >
        <PlusIcon width={16} height={16} />
        Add a capability
      </button>
      <div className="cap-add-body" id={bodyId} inert={!open}>
        <form className="cap-add-form" onSubmit={submit}>
          <div className="cap-add-fields">
            <select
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
                <option key={o.capability} value={o.capability}>
                  {label(o.capability)}
                </option>
              ))}
            </select>
            {choice.modifiers.length > 0 && (
              <MultiSelect
                label={`${label(capability)} modifiers`}
                placeholder="No modifiers"
                value={modifiers}
                onChange={setModifiers}
                disabled={busy}
                options={choice.modifiers.map((m) => ({
                  value: m,
                  label: label(m),
                  description: catalog.describeModifier(capability, m),
                }))}
              />
            )}
            <button type="submit" aria-busy={busy || undefined} disabled={busy}>
              Add
            </button>
          </div>
          <Description capability={capability} />
        </form>
      </div>
    </div>
  )
}

function CapabilityHead({ capability, children }: { capability: Capability; children?: ReactNode }) {
  return (
    <div className="cap-head">
      <div className="cap-text">
        <p className="cap-name">{label(capability)}</p>
        <Description capability={capability} />
      </div>
      {children}
    </div>
  )
}

function Description({ capability }: { capability: Capability }) {
  const catalog = useCatalog()
  const description = catalog.def(capability)?.description
  if (description) return <p className="muted small">{description}</p>
  if (!catalog.isPending) return null
  return (
    <span className="skeleton-line small">
      <Skeleton width="60%" height="0.75em" />
    </span>
  )
}

function ModifierChips({ capability, modifiers }: { capability: Capability; modifiers: Modifier[] }) {
  const catalog = useCatalog()
  return (
    <ul className="chips" aria-label={`${label(capability)} modifiers`}>
      {modifiers.map((m) => (
        <li key={m} className="chip" title={catalog.describeModifier(capability, m)}>
          {label(m)}
        </li>
      ))}
    </ul>
  )
}

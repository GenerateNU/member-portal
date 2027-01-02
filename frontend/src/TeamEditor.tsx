import { PlusIcon } from 'lucide-react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useRef, useState, type FormEvent } from 'react'
import { createTeamMutation, listTeamsOptions, listTeamsQueryKey, setTeamMutation, type User } from './api/client'
import { useBranches } from './branches'
import { useRefetchMember } from './hooks/useRefetchMember'
import { Select } from './Select'
import { SEMESTER_LABELS, SEMESTERS, semesterOf, teamLabel } from './teams'
import { Button } from './ui/Button'
import { ErrorMessage } from './ui/ErrorMessage'
import { Input } from './ui/FormControls'
import { Modal } from './ui/Modal'
import { closeModal } from './ui/closeModal'
import { useToast } from './useToast'

const NO_TEAM = ''

type Props = { user: Pick<User, 'id' | 'branch' | 'team'>; onSaved?: (user: User) => void }

export function TeamEditor({ user, onSaved }: Props) {
  const refetchMember = useRefetchMember(user.id)
  const teams = useQuery(listTeamsOptions())
  const showToast = useToast()
  const setTeam = useMutation({
    ...setTeamMutation(),
    onSuccess: async (saved) => {
      onSaved?.(saved)
      await refetchMember()
      showToast(saved.team ? `Team changed to ${teamLabel(saved.team)}.` : 'Team removed.')
    },
  })
  const shownTeamId = setTeam.isPending ? setTeam.variables.body.teamId : user.team?.id
  const branchTeams = teams.data?.filter((t) => t.branch === user.branch) ?? (user.team ? [user.team] : [])
  const assign = (teamId?: string) => setTeam.mutate({ path: { userId: user.id }, body: { teamId } })

  if (!user.branch) return <span className="text-muted">Needs a branch first</span>

  return (
    <div className="flex max-w-md flex-col items-start gap-2">
      <Select
        className="w-full"
        label="Team"
        value={shownTeamId ?? NO_TEAM}
        pending={teams.isPending || setTeam.isPending}
        options={[{ value: NO_TEAM, label: 'None' }, ...branchTeams.map((t) => ({ value: t.id, label: teamLabel(t) }))]}
        onChange={(id) => assign(id === NO_TEAM ? undefined : id)}
      />
      <ErrorMessage role="alert" error={teams.error} fallback="Could not load the teams" />
      <ErrorMessage role="alert" error={setTeam.error} />
      <CreateTeam branch={user.branch} onCreated={assign} />
    </div>
  )
}

type CreateTeamProps = { branch: string; onCreated: (teamId: string) => void }

function CreateTeam({ branch, onCreated }: CreateTeamProps) {
  const [open, setOpen] = useState(false)
  return (
    <>
      <Button
        variant="link"
        className="inline-flex items-center gap-1"
        aria-haspopup="dialog"
        onClick={() => setOpen(true)}
      >
        <PlusIcon size={16} />
        Create a team
      </Button>
      {open && <CreateTeamModal branch={branch} onCreated={onCreated} onClose={() => setOpen(false)} />}
    </>
  )
}

const fieldClassName = 'flex min-w-0 flex-col gap-1'
const fieldLabelClassName = 'text-sm font-medium'

function CreateTeamModal({ branch, onCreated, onClose }: CreateTeamProps & { onClose: () => void }) {
  const queryClient = useQueryClient()
  const branchName = useBranches().data?.find((b) => b.id === branch)?.name ?? branch
  const modal = useRef<HTMLDialogElement>(null)
  const [name, setName] = useState('')
  const [semester, setSemester] = useState(() => semesterOf(new Date()))
  const [year, setYear] = useState(() => new Date().getFullYear().toString())
  const showToast = useToast()
  const createTeam = useMutation({
    ...createTeamMutation(),
    onSuccess: async (team) => {
      await queryClient.invalidateQueries({ queryKey: listTeamsQueryKey() })
      await closeModal(modal.current)
      showToast(`Created ${teamLabel(team)}.`)
      onCreated(team.id)
    },
  })
  const busy = createTeam.isPending

  function submit(e: FormEvent) {
    e.preventDefault()
    if (name.trim() && !busy) createTeam.mutate({ body: { name: name.trim(), branch, semester, year: Number(year) } })
  }

  return (
    <Modal ref={modal} title={`Create a team in ${branchName}`} onClose={onClose} locked={busy}>
      <form className="mt-4 flex flex-col gap-4" onSubmit={submit}>
        <label className={fieldClassName}>
          <span className={fieldLabelClassName}>Name</span>
          <Input
            required
            maxLength={100}
            autoComplete="off"
            value={name}
            disabled={busy}
            onChange={(e) => setName(e.target.value)}
          />
        </label>
        <div className="grid grid-cols-2 gap-4">
          <div className={fieldClassName}>
            <span className={fieldLabelClassName} aria-hidden="true">
              Semester
            </span>
            <Select
              label="Semester"
              value={semester}
              disabled={busy}
              options={SEMESTERS.map((s) => ({ value: s, label: SEMESTER_LABELS[s] }))}
              onChange={setSemester}
            />
          </div>
          <label className={fieldClassName}>
            <span className={fieldLabelClassName}>Year</span>
            <Input
              type="number"
              required
              min={2000}
              max={2100}
              value={year}
              disabled={busy}
              onChange={(e) => setYear(e.target.value)}
            />
          </label>
        </div>
        <ErrorMessage role="alert" error={createTeam.error} />
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="secondary" disabled={busy} onClick={() => void closeModal(modal.current)}>
            Cancel
          </Button>
          <Button type="submit" busy={busy} disabled={!name.trim()}>
            Create and assign
          </Button>
        </div>
      </form>
    </Modal>
  )
}

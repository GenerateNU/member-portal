import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import {
  createTeamMutation,
  errorMessage,
  listTeamsOptions,
  listTeamsQueryKey,
  setTeamMutation,
  type User,
} from './api/client'
import { useRefetchMember } from './hooks/useRefetchMember'
import { Select } from './Select'
import { Button } from './ui/Button'
import { ErrorText } from './ui/ErrorText'
import { Input } from './ui/FormControls'

const NO_TEAM = ''

export function TeamEditor({ user, onSaved }: { user: Pick<User, 'id' | 'team'>; onSaved?: (user: User) => void }) {
  const refetchMember = useRefetchMember(user.id)
  const teams = useQuery(listTeamsOptions())
  const setTeam = useMutation({
    ...setTeamMutation(),
    onSuccess: async (saved) => {
      onSaved?.(saved)
      await refetchMember()
    },
  })
  const shownTeamId = setTeam.isPending ? setTeam.variables.body.teamId : user.team?.id
  const knownTeams = teams.data ?? (user.team ? [user.team] : [])
  const assign = (teamId?: number) => setTeam.mutate({ path: { userId: user.id }, body: { teamId } })

  return (
    <div className="flex max-w-md flex-col items-start gap-2">
      <Select
        className="w-full"
        label="Team"
        value={shownTeamId?.toString() ?? NO_TEAM}
        pending={teams.isPending || setTeam.isPending}
        options={[
          { value: NO_TEAM, label: 'None' },
          ...knownTeams.map((t) => ({ value: t.id.toString(), label: t.name })),
        ]}
        onChange={(id) => assign(id === NO_TEAM ? undefined : Number(id))}
      />
      {teams.error && <ErrorText role="alert">{errorMessage(teams.error, 'Could not load the teams')}</ErrorText>}
      {setTeam.error && <ErrorText role="alert">{errorMessage(setTeam.error)}</ErrorText>}
      <CreateTeam onCreated={assign} />
    </div>
  )
}

function CreateTeam({ onCreated }: { onCreated: (teamId: number) => void }) {
  const queryClient = useQueryClient()
  const [name, setName] = useState<string | null>(null)
  const createTeam = useMutation({
    ...createTeamMutation(),
    onSuccess: async (team) => {
      await queryClient.invalidateQueries({ queryKey: listTeamsQueryKey() })
      setName(null)
      onCreated(team.id)
    },
  })

  function close() {
    setName(null)
    createTeam.reset()
  }

  function submit(e: FormEvent) {
    e.preventDefault()
    if (name?.trim()) createTeam.mutate({ body: { name: name.trim() } })
  }

  if (name === null) {
    return (
      <Button variant="link" onClick={() => setName('')}>
        Create a team
      </Button>
    )
  }
  return (
    <>
      <form className="flex w-full flex-wrap gap-2" onSubmit={submit}>
        <Input
          className="basis-full"
          aria-label="New team name"
          placeholder="New team name"
          autoFocus
          maxLength={100}
          value={name}
          disabled={createTeam.isPending}
          onChange={(e) => setName(e.target.value)}
        />
        <Button type="submit" busy={createTeam.isPending} disabled={!name.trim()}>
          Create and assign
        </Button>
        <Button variant="secondary" disabled={createTeam.isPending} onClick={close}>
          Cancel
        </Button>
      </form>
      {createTeam.error && <ErrorText role="alert">{errorMessage(createTeam.error)}</ErrorText>}
    </>
  )
}

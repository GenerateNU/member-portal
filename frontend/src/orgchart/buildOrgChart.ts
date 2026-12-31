import type { Branch, OrgChartMember } from '../api/client'
import { memberDisplayName } from '../names'
import { ROLES_IN_RANK_ORDER, type Role } from '../roles'
import { teamLabel } from '../teams'

export type OrgChartNode = {
  id: string
  title: string
  subtitle: string
  /** Cards of the same level line up in one row. */
  level: 0 | 1 | 2 | 3 | 4
  /** The branch's color, or gray for people without one. Absent on the top card. */
  color?: string
  people: OrgChartMember[]
  /** Shown when nobody holds the position. */
  emptyText?: string
  /** For a node that mixes roles, which its subtitle can't name. */
  showRoles?: boolean
  children: OrgChartNode[]
}

/** Everyone in one tree: executive directors, then each branch's directors, chiefs, and its teams' leads and members. */
export function buildOrgChart(members: OrgChartMember[], branches: Branch[]): OrgChartNode {
  const people = members.toSorted((a, b) => memberDisplayName(a).localeCompare(memberDisplayName(b)))
  const executiveDirectors = withRole(people, 'executive_director')
  const others = people.filter((u) => u.role !== 'executive_director')
  const unassigned = others.filter((u) => !u.branch)

  const children = branches.map((branch) =>
    branchNode(
      branch,
      others.filter((u) => u.branch === branch.id),
    ),
  )
  if (unassigned.length > 0) children.push(noBranchNode(unassigned))

  return {
    id: 'generate',
    title: 'Generate',
    subtitle: executiveDirectors.length > 1 ? 'Executive Directors' : 'Executive Director',
    level: 0,
    people: executiveDirectors,
    emptyText: 'No executive director yet',
    children,
  }
}

export function countPeopleBelow(node: OrgChartNode): number {
  return node.children.reduce((total, child) => total + child.people.length + countPeopleBelow(child), 0)
}

function withRole(people: OrgChartMember[], role: Role) {
  return people.filter((u) => u.role === role)
}

function branchNode({ id, name, color }: Branch, people: OrgChartMember[]): OrgChartNode {
  const chiefs = withRole(people, 'chief')
  const teams = teamNodes(id, color, people)
  return {
    id,
    title: name,
    subtitle: 'Directors',
    level: 1,
    color,
    people: withRole(people, 'director'),
    emptyText: 'No director yet',
    children:
      chiefs.length > 0
        ? [{ id: `${id}/chiefs`, title: name, subtitle: 'Chiefs', level: 2, color, people: chiefs, children: teams }]
        : teams,
  }
}

function teamNodes(branchId: string, color: string, people: OrgChartMember[]): OrgChartNode[] {
  const leads = withRole(people, 'lead')
  const members = withRole(people, 'member')

  const teams = new Map([...leads, ...members].flatMap((u) => (u.team ? [[u.team.id, u.team]] : [])))
  const nodes = [...teams.values()]
    .map((team): OrgChartNode => {
      const title = teamLabel(team)
      const teamMembers = members.filter((u) => u.team?.id === team.id)
      return {
        id: team.id,
        title,
        subtitle: 'Leads',
        level: 3,
        color,
        people: leads.filter((u) => u.team?.id === team.id),
        emptyText: 'No lead yet',
        children:
          teamMembers.length > 0
            ? [
                {
                  id: `${team.id}/members`,
                  title,
                  subtitle: 'Members',
                  level: 4,
                  color,
                  people: teamMembers,
                  children: [],
                },
              ]
            : [],
      }
    })
    .toSorted((a, b) => a.title.localeCompare(b.title))

  const branchLeads = leads.filter((u) => !u.team)
  if (branchLeads.length > 0) {
    nodes.unshift({
      id: `${branchId}/leads`,
      title: 'Whole branch',
      subtitle: 'Leads',
      level: 3,
      color,
      people: branchLeads,
      children: [],
    })
  }
  const teamlessMembers = members.filter((u) => !u.team)
  if (teamlessMembers.length > 0) {
    nodes.push({
      id: `${branchId}/members`,
      title: 'No team',
      subtitle: 'Members',
      level: 4,
      color,
      people: teamlessMembers,
      children: [],
    })
  }
  return nodes
}

function noBranchNode(people: OrgChartMember[]): OrgChartNode {
  const title = 'No branch'
  const color = 'var(--color-gray-400)'
  // Highest role first. The sort is stable, so names stay in order within a role.
  const ranked = people.toSorted((a, b) => ROLES_IN_RANK_ORDER.indexOf(b.role) - ROLES_IN_RANK_ORDER.indexOf(a.role))
  return {
    id: 'no-branch',
    title,
    subtitle: 'Not assigned yet',
    color,
    level: 1,
    people: [],
    children: [
      {
        id: 'no-branch/people',
        title,
        subtitle: 'Everyone',
        color,
        level: 2,
        people: ranked,
        showRoles: true,
        children: [],
      },
    ],
  }
}

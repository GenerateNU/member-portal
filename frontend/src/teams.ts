import type { Team } from './api/client'

export type Semester = Team['semester']

export const SEMESTER_LABELS: Record<Semester, string> = {
  spring: 'Spring',
  fall: 'Fall',
}

export const SEMESTERS = Object.keys(SEMESTER_LABELS) as Semester[]

export function semesterOf(date: Date): Semester {
  return date.getMonth() < 6 ? 'spring' : 'fall'
}

/** Includes the semester, since a team name can be used again in another one. */
export function teamLabel({ name, semester, year }: Team) {
  return `${name} (${SEMESTER_LABELS[semester]} ${year})`
}

import type { ActivityDetails, Exercise, WorkoutSet } from '../api/types'
import { ApiError } from '../api/client'
import { isoToMinutes } from './duration'
import { currentLocale, formatInteger, formatNumber, t } from './i18n'

export function parseWorkoutId(param: string | undefined): number | null {
  return param !== undefined && /^\d+$/.test(param) ? Number(param) : null
}

export function isNotFoundError(error: unknown): boolean {
  return error instanceof ApiError && error.status === 404
}

export function isWorkoutPageType(activityType: string): boolean {
  return activityType === 'WEIGHTS'
}

export function setCount(details: ActivityDetails | null): number {
  return (details?.exerciseList ?? []).reduce((total, exercise) => total + (exercise.workoutSetList ?? []).length, 0)
}

export function workoutVolume(details: ActivityDetails | null): number {
  let volume = 0
  for (const exercise of details?.exerciseList ?? []) {
    for (const set of exercise.workoutSetList ?? []) {
      if (set.weight !== null && set.reps !== null) volume += set.weight * set.reps
    }
  }
  return volume
}

export function formatVolume(volume: number): string {
  return formatInteger(Math.round(volume))
}

function nonBlank(value: string | null | undefined): string | null {
  const trimmed = (value ?? '').trim()
  return trimmed === '' ? null : trimmed
}

export function formatSessionCount(count: number): string {
  return t(count === 1 ? 'workouts.count.one' : 'workouts.count.other', { count })
}

export function formatTarget(exercise: Exercise): string | null {
  const sets =
    exercise.targetSets === null || exercise.targetSets === undefined
      ? null
      : t(exercise.targetSets === 1 ? 'workouts.target.sets.one' : 'workouts.target.sets.other', {
          count: exercise.targetSets,
        })
  const repsText = nonBlank(exercise.targetReps)
  const reps = repsText === null ? null : t('workouts.target.reps', { reps: repsText })
  const rirText = nonBlank(exercise.repsInReserve)
  const rir = rirText === null ? null : t('workouts.exercise.rir', { value: rirText })

  const volumePart = [sets, reps].filter((part): part is string => part !== null).join(' × ')
  const parts = [volumePart === '' ? null : volumePart, rir].filter((part): part is string => part !== null)
  if (parts.length === 0) return null
  return t('workouts.target.label', { parts: parts.join(' · ') })
}

export function formatSetChip(set: WorkoutSet): string {
  const weight = set.weight === null ? '—' : formatNumber(set.weight)
  const reps = set.reps === null ? '—' : String(set.reps)
  return `${weight} × ${reps}`
}

export function formatExerciseIndex(index: number): string {
  return String(index + 1).padStart(2, '0')
}

export function formatWorkoutWhen(startedAt: string, duration: string | null, timeZone?: string): string {
  const start = new Date(startedAt)
  const locale = currentLocale()
  const weekday = start.toLocaleDateString(locale, { weekday: 'long', timeZone })
  const rest = start.toLocaleDateString(locale, { day: 'numeric', month: 'long', year: 'numeric', timeZone })
  const date = `${weekday}, ${rest}`
  if (duration === null) return date

  const end = new Date(start.getTime() + isoToMinutes(duration) * 60_000)
  const time = (value: Date) =>
    value.toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit', hourCycle: 'h23', timeZone })
  return `${date} · ${time(start)} – ${time(end)}`
}

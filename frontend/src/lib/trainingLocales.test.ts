import { describe, expect, it } from 'vitest'
import { buildCatalog, LANGUAGES, type Messages } from './i18n'

const catalog = buildCatalog(
  import.meta.glob<Messages>('../locales/*/*.json', { eager: true, import: 'default' }),
)

const AREAS = ['workouts', 'aerobic', 'diet']

const REQUIRED: Record<string, string[]> = {
  workouts: [
    'type.RUNNING',
    'type.WEIGHTS',
    'type.WALKING',
    'type.AEROBIC',
    'type.CYCLING',
    'type.SWIMMING',
    'type.ROWING',
    'type.TREADMILL',
    'count.one',
    'count.other',
    'title',
    'new',
    'edit',
    'delete',
    'deleteConfirm',
    'deleteOk',
    'empty',
    'noDetails',
    'titleWithDuration',
    'notes',
    'exercises.title',
    'exercises.count',
    'exercises.empty',
    'media.title',
    'media.deleteConfirm',
    'media.remove',
    'media.uploading',
    'media.add',
    'media.empty',
    'back',
    'notFound',
    'detailTitle',
    'editShort',
    'stat.duration',
    'stat.sets',
    'stat.volume',
    'unit.min',
    'unit.kg',
    'form.type',
    'form.startedAt',
    'form.duration',
    'form.cancel',
    'form.save',
    'form.add',
    'exercise.target',
    'exercise.rir',
    'set.weight',
    'target.label',
    'target.sets.one',
    'target.sets.other',
    'target.reps',
    'duration.minutes',
    'duration.hours',
    'duration.hoursMinutes',
    'editor.name',
    'editor.removeExercise',
    'editor.targetSets',
    'editor.targetSetsHint',
    'editor.targetReps',
    'editor.targetRepsHint',
    'editor.rir',
    'editor.rirHint',
    'editor.setWeight',
    'editor.setReps',
    'editor.removeSet',
    'editor.reps',
    'editor.addSet',
    'editor.comment',
    'editor.videoUrl',
    'editor.addExercise',
  ],
  aerobic: [
    'kicker',
    'title',
    'add',
    'deleteConfirm',
    'deleteOk',
    'delete',
    'empty',
    'head.date',
    'head.activity',
    'head.minutes',
    'form.title',
    'form.activity',
    'form.date',
    'form.minutes',
    'form.note',
    'form.notePlaceholder',
    'form.cancel',
    'weeks.title',
    'weeks.range',
    'weeks.thisWeek',
    'weeks.average',
    'weeks.best',
    'weeks.chartAria',
    'unit.min',
  ],
  diet: [
    'title',
    ...['ON_PLAN', 'MORE', 'LESS', 'OUTSIDE'].flatMap((status) =>
      ['letter', 'counter', 'legend', 'button'].map((kind) => `status.${status}.${kind}`),
    ),
    'notLogged',
    'prevMonth',
    'nextMonth',
    'hint',
    'today',
    'dayAria',
    'dialog.kicker',
    'dialog.groupAria',
    'dialog.comment',
    'dialog.commentPlaceholder',
    'dialog.clear',
    'dialog.done',
  ],
}

function placeholders(text: string): string[] {
  return [...new Set([...text.matchAll(/\{(\w+)\}/g)].map((match) => match[1]))].sort()
}

describe('training locale files', () => {
  it('exist for both languages', () => {
    for (const language of LANGUAGES) {
      for (const area of AREAS) {
        expect(catalog[language]?.[area], `${language}/${area}`).toBeDefined()
      }
    }
  })

  it('contain every key of the spec', () => {
    for (const language of LANGUAGES) {
      for (const area of AREAS) {
        for (const key of REQUIRED[area]) {
          expect(catalog[language]?.[area]?.[key], `${language}/${area}: ${key}`).toBeTypeOf('string')
        }
      }
    }
  })

  it('use the same placeholders in Estonian and English', () => {
    for (const area of AREAS) {
      for (const [key, english] of Object.entries(catalog.en[area])) {
        const estonian = catalog.et[area][key]
        let expected = placeholders(english)
        if (area === 'aerobic' && key === 'kicker') expected = expected.filter((name) => name !== 'monthName')
        expect(placeholders(estonian), `${area}: ${key}`).toEqual(expected)
      }
    }
  })
})

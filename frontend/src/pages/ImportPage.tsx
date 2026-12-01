import { useState, type ChangeEvent, type DragEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { Alert, Button, Checkbox, Input, Select, Steps, Tag } from 'antd'
import { CheckOutlined, FileTextOutlined, InboxOutlined } from '@ant-design/icons'
import '../styles/import.css'
import { importsApi } from '../api/imports'
import type { ImportPreview, ImportResult } from '../api/types'
import { ErrorMessage } from '../components/ErrorMessage'
import { ExerciseDetails } from '../components/ExerciseDetails'
import { useLanguage } from '../i18n/LanguageContext'
import { formatShortDate, todayIso } from '../lib/dates'
import { formatInteger, t } from '../lib/i18n'
import {
  countText,
  entriesSummaryText,
  initialSelection,
  leftOutText,
  selectedCounts,
  toConfirmRequest,
  unreadableText,
  workoutDateProblem,
  workoutsWithDateProblem,
  yearSentenceParts,
  type ImportSelection,
} from '../lib/importing'

import { staggerDelay } from '../lib/motion'
import { remainingReadingMs, SKELETON_ROWS } from '../lib/importReading'

type Stage = 'upload' | 'reading' | 'review' | 'done'

const STAGES: Stage[] = ['upload', 'review', 'done']

function yearsOffered(assumed: number): number[] {
  const latest = Math.max(new Date().getFullYear(), assumed)
  const years = Array.from({ length: YEARS_OFFERED }, (_, i) => latest - i)
  return years.includes(assumed) ? years : [...years, assumed]
}

const SKIPPED_SHOWN = 15
const YEARS_OFFERED = 15

export function ImportPage() {
  useLanguage()
  const navigate = useNavigate()
  const [stage, setStage] = useState<Stage>('upload')
  const [file, setFile] = useState<File | null>(null)
  const [fileName, setFileName] = useState('')
  const [preview, setPreview] = useState<ImportPreview | null>(null)
  const [selection, setSelection] = useState<ImportSelection>({ workouts: [], weights: [], steps: [] })
  const [result, setResult] = useState<ImportResult | null>(null)
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)
  const [dragging, setDragging] = useState(false)

  async function read(file: File, year?: number) {
    const fromUpload = stage === 'upload'
    const startedAt = Date.now()
    setError(null)
    setBusy(true)
    if (fromUpload) {
      setFileName(file.name)
      setStage('reading')
    }
    async function waitMinimum() {
      if (!fromUpload) return
      const remaining = remainingReadingMs(startedAt, Date.now())
      if (remaining > 0) await new Promise((resolve) => setTimeout(resolve, remaining))
    }
    try {
      const read = await importsApi.preview(file, year)
      await waitMinimum()
      setFile(file)
      setFileName(file.name)
      setPreview(read)
      setSelection(initialSelection(read))
      setStage('review')
    } catch (err) {
      await waitMinimum()
      setError(err)
      if (fromUpload) setStage('upload')
    } finally {
      setBusy(false)
    }
  }

  function onChoose(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0]
    e.target.value = ''
    if (file) void read(file)
  }

  function onDrop(e: DragEvent<HTMLLabelElement>) {
    e.preventDefault()
    setDragging(false)
    const file = e.dataTransfer.files?.[0]
    if (file && !busy) void read(file)
  }

  function startOver() {
    setStage('upload')
    setPreview(null)
    setResult(null)
    setError(null)
  }

  async function confirm() {
    if (!preview) return
    setError(null)
    setBusy(true)
    try {
      setResult(await importsApi.confirm(toConfirmRequest(preview, selection)))
      setStage('done')
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  function setWorkout(index: number, change: Partial<ImportSelection['workouts'][number]>) {
    setSelection((current) => ({
      ...current,
      workouts: current.workouts.map((workout, i) => (i === index ? { ...workout, ...change } : workout)),
    }))
  }

  function setRow(kind: 'weights' | 'steps', index: number, include: boolean) {
    setSelection((current) => ({
      ...current,
      [kind]: current[kind].map((value, i) => (i === index ? include : value)),
    }))
  }

  function setAllRows(kind: 'weights' | 'steps', include: boolean) {
    setSelection((current) => ({ ...current, [kind]: current[kind].map(() => include) }))
  }

  const counts = selectedCounts(selection)
  const today = todayIso()
  const dateProblems = workoutsWithDateProblem(selection, today)
  const nothingFound =
    preview !== null && preview.workouts.length === 0 && preview.weights.length === 0 && preview.steps.length === 0

  return (
    <>
      <header className="page-header">
        <div>
          <div className="page-kicker">{t('import.kicker')}</div>
          <h1>{t('import.title')}</h1>
        </div>
      </header>
      <Steps
        size="small"
        current={stage === 'reading' ? 1 : STAGES.indexOf(stage)}
        items={[
          { title: t('import.step.upload') },
          { title: t('import.step.review') },
          { title: t('import.step.done') },
        ]}
      />
      <ErrorMessage error={error} />

      {stage === 'upload' && (
        <section className="panel">
          <label
            className={
              dragging
                ? 'import-drop import-drop-active import-drop-zone import-drop-zone-active'
                : 'import-drop import-drop-zone'
            }
            onDragOver={(e) => {
              e.preventDefault()
              setDragging(true)
            }}
            onDragLeave={() => setDragging(false)}
            onDrop={onDrop}
          >
            <InboxOutlined aria-hidden="true" style={{ fontSize: 32 }} />
            <strong>{t('import.drop.title')}</strong>
            <span className="muted">{t('import.drop.hint')}</span>
            <input type="file" accept=".csv,text/csv" onChange={onChoose} hidden />
          </label>
          <p className="muted">{t('import.upload.note')}</p>
        </section>
      )}

      {stage === 'reading' && (
        <section className="panel" aria-live="polite">
          <div className="import-reading-line">
            <FileTextOutlined aria-hidden="true" />
            <span className="import-reading-name">{fileName}</span>
            <span className="import-reading-text">{t('import.reading')}</span>
          </div>
          <div className="import-skeleton" aria-hidden="true">
            {SKELETON_ROWS.map(([first, second], index) => (
              <div
                className="import-skeleton-row"
                key={index}
                style={{
                  animationDelay: `${staggerDelay(index, { baseMs: 200, stepMs: 240, maxMs: 1400 })}ms`,
                }}
              >
                <div className="import-skeleton-square" />
                <div className="import-skeleton-bar import-skeleton-bar-fixed" />
                <div className="import-skeleton-bar" style={{ width: `${first}%` }} />
                <div className="import-skeleton-bar" style={{ width: `${second}%` }} />
              </div>
            ))}
            <div className="import-scan" />
          </div>
        </section>
      )}

      {stage === 'review' && preview && (
        <>
          <section className="panel">
            <div className="panel-head">
              <h2>{fileName}</h2>
              <Button onClick={startOver} disabled={busy}>
                {t('import.chooseAnother')}
              </Button>
            </div>
            {preview.assumedYear !== null && (
              <Alert
                type="info"
                showIcon
                title={t('import.year.title')}
                description={
                  <span>
                    {yearSentenceParts().before}
                    <Select
                      size="small"
                      aria-label={t('import.year.label')}
                      value={preview.assumedYear}
                      disabled={busy}
                      options={yearsOffered(preview.assumedYear).map((year) => ({ value: year, label: String(year) }))}
                      onChange={(year) => file && void read(file, year)}
                    />
                    {yearSentenceParts().after}
                  </span>
                }
              />
            )}
            {nothingFound && (
              <div className="empty">
                {preview.unchangedWeights + preview.unchangedSteps > 0
                  ? t('import.empty.allPresent')
                  : t('import.empty.nothing')}
              </div>
            )}
            {preview.unchangedWeights + preview.unchangedSteps > 0 && !nothingFound && (
              <p className="muted">{leftOutText(preview.unchangedWeights, preview.unchangedSteps)}</p>
            )}
            {preview.unreadableRows > 0 && (
              <Alert
                type="warning"
                showIcon
                title={unreadableText(preview.kind, preview.unreadableRows)}
                description={
                  preview.skippedEntries.length > 0 && (
                    <ul className="import-skipped">
                      {preview.skippedEntries.slice(0, SKIPPED_SHOWN).map((entry) => (
                        <li key={`${entry.row}-${entry.workout}`}>
                          {t('import.skipped.row', {
                            row: entry.row,
                            exercise: entry.exercise ?? t('import.skipped.noExercise'),
                            workout: entry.workout,
                          })}
                        </li>
                      ))}
                      {preview.skippedEntries.length > SKIPPED_SHOWN && (
                        <li>{t('import.skipped.more', { count: preview.skippedEntries.length - SKIPPED_SHOWN })}</li>
                      )}
                    </ul>
                  )
                }
              />
            )}
          </section>

          {preview.workouts.length > 0 && (
            <section className="panel">
              <div className="panel-head">
                <h2>{t('import.workouts.title')}</h2>
                <span>{t('import.selected', { count: counts.workouts, total: preview.workouts.length })}</span>
              </div>
              <div className="stack">
                {preview.workouts.map((workout, index) => (
                  <div
                    className="import-workout m-rise"
                    key={index}
                    style={{ animationDelay: `${staggerDelay(index, { baseMs: 100, stepMs: 45, maxMs: 600 })}ms` }}
                  >
                    <div className="row">
                      <Checkbox
                        checked={selection.workouts[index].include}
                        onChange={(e) => setWorkout(index, { include: e.target.checked })}
                      >
                        <strong>{workout.label}</strong>
                      </Checkbox>
                      {workout.alreadyImported && <Tag color="gold">{t('import.tag.alreadyImported')}</Tag>}
                      <Input
                        type="date"
                        aria-label={t('import.workout.dateLabel', { label: workout.label })}
                        style={{ width: 170, marginLeft: 'auto' }}
                        max={today}
                        value={selection.workouts[index].date}
                        status={
                          workoutDateProblem(selection.workouts[index], today) === 'future'
                            ? 'error'
                            : workoutDateProblem(selection.workouts[index], today) === 'missing'
                              ? 'warning'
                              : undefined
                        }
                        onChange={(e) => setWorkout(index, { date: e.target.value })}
                      />
                    </div>
                    <ExerciseDetails details={workout.details} />
                  </div>
                ))}
              </div>
            </section>
          )}

          {preview.weights.length > 0 && (
            <section className="panel">
              <div className="panel-head">
                <h2>{t('import.weights.title')}</h2>
                <span className="row">
                  {t('import.selected', { count: counts.weights, total: preview.weights.length })}
                  <Button size="small" onClick={() => setAllRows('weights', true)}>
                    {t('import.all')}
                  </Button>
                  <Button size="small" onClick={() => setAllRows('weights', false)}>
                    {t('import.none')}
                  </Button>
                </span>
              </div>
              <div className="import-rows">
                {preview.weights.map((row, index) => (
                  <Checkbox
                    key={row.date}
                    checked={selection.weights[index]}
                    onChange={(e) => setRow('weights', index, e.target.checked)}
                  >
                    <span className="import-date">{formatShortDate(row.date)} {row.date.slice(0, 4)}</span>
                    {row.existingWeightKg === null ? (
                      <span>{t('import.weightValue', { value: row.weightKg })}</span>
                    ) : (
                      <span>
                        <span className="muted">{row.existingWeightKg} →</span>{' '}
                        {t('import.weightValue', { value: row.weightKg })}{' '}
                        <Tag color="gold">{t('import.tag.replaces')}</Tag>
                      </span>
                    )}
                  </Checkbox>
                ))}
              </div>
            </section>
          )}

          {preview.steps.length > 0 && (
            <section className="panel">
              <div className="panel-head">
                <h2>{t('import.steps.title')}</h2>
                <span className="row">
                  {t('import.selected', { count: counts.steps, total: preview.steps.length })}
                  <Button size="small" onClick={() => setAllRows('steps', true)}>
                    {t('import.all')}
                  </Button>
                  <Button size="small" onClick={() => setAllRows('steps', false)}>
                    {t('import.none')}
                  </Button>
                </span>
              </div>
              <div className="import-rows">
                {preview.steps.map((row, index) => (
                  <Checkbox
                    key={row.date}
                    checked={selection.steps[index]}
                    onChange={(e) => setRow('steps', index, e.target.checked)}
                  >
                    <span className="import-date">{formatShortDate(row.date)} {row.date.slice(0, 4)}</span>
                    {row.existingSteps === null ? (
                      <span>{formatInteger(row.steps)}</span>
                    ) : (
                      <span>
                        <span className="muted">{formatInteger(row.existingSteps)} →</span>{' '}
                        {formatInteger(row.steps)} <Tag color="gold">{t('import.tag.replaces')}</Tag>
                      </span>
                    )}
                  </Checkbox>
                ))}
              </div>
            </section>
          )}

          {!nothingFound && (
            <section className="panel">
              <div className="row" style={{ justifyContent: 'space-between' }}>
                <span>
                  {entriesSummaryText('import.summary.willBeWritten', counts)}
                  {dateProblems > 0 && (
                    <span className="muted"> {countText('import.dateProblem', dateProblems)}</span>
                  )}
                </span>
                <Button
                  type="primary"
                  loading={busy}
                  disabled={counts.total === 0 || dateProblems > 0}
                  onClick={() => void confirm()}
                >
                  {countText('import.confirm', counts.total)}
                </Button>
              </div>
            </section>
          )}
        </>
      )}

      {stage === 'done' && result && (
        <section className="panel">
          <div className="import-check m-pop" style={{ animationDelay: '0.15s' }} aria-hidden="true">
            <CheckOutlined />
          </div>
          <div className="panel-head">
            <h2>{t('import.done.title')}</h2>
          </div>
          <p>{entriesSummaryText('import.done.summary', result)}</p>
          <div className="row">
            <Button type="primary" onClick={() => navigate('/')}>
              {t('import.done.dashboard')}
            </Button>
            <Button onClick={() => navigate('/activities')}>{t('import.done.workouts')}</Button>
            <Button onClick={startOver}>{t('import.done.another')}</Button>
          </div>
        </section>
      )}
    </>
  )
}

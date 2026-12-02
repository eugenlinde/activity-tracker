import { useCallback, useEffect, useState } from 'react'
import { Link, useLocation, useParams } from 'react-router-dom'
import { Button, Modal, Tag } from 'antd'
import { activitiesApi } from '../api/activities'
import type { ActivityRequest, ActivityResponse } from '../api/types'
import { ActivityForm } from '../components/ActivityForm'
import { ActivityMedia } from '../components/ActivityMedia'
import { ErrorMessage } from '../components/ErrorMessage'
import { useLanguage } from '../i18n/LanguageContext'
import { isDemoPath, pathFor } from '../lib/demo'
import { exerciseCount } from '../lib/details'
import { isoToMinutes } from '../lib/duration'
import { staggerDelay } from '../lib/motion'
import { ACTIVITIES_ROUTE } from '../lib/routes'
import { useCountUp } from '../lib/useCountUp'
import '../styles/workouts.css'
import {
  formatExerciseIndex,
  formatSetChip,
  formatTarget,
  formatVolume,
  formatWorkoutWhen,
  isNotFoundError,
  isWorkoutPageType,
  parseWorkoutId,
  setCount,
  workoutVolume,
} from '../lib/workout'

function BackLink() {
  const { t } = useLanguage()
  const demo = isDemoPath(useLocation().pathname)
  return (
    <Link to={pathFor(ACTIVITIES_ROUTE, demo)} className="back-link">
      {t('workouts.back')}
    </Link>
  )
}

export function WorkoutPage() {
  const { t } = useLanguage()
  const { id: idParam } = useParams()
  const id = parseWorkoutId(idParam)
  const [activity, setActivity] = useState<ActivityResponse | null>(null)
  const [loaded, setLoaded] = useState(false)
  const [notFound, setNotFound] = useState(false)
  const [error, setError] = useState<unknown>(null)
  const [editing, setEditing] = useState(false)

  const durationValue = useCountUp(
    activity === null || activity.duration === null ? null : isoToMinutes(activity.duration),
  )
  const exercisesValue = useCountUp(activity === null ? null : exerciseCount(activity.details))
  const setsValue = useCountUp(activity === null ? null : setCount(activity.details))
  const volumeValue = useCountUp(activity === null ? null : workoutVolume(activity.details))

  const load = useCallback(async () => {
    if (id === null) return
    try {
      setActivity(await activitiesApi.get(id))
      setNotFound(false)
      setError(null)
    } catch (err) {
      if (isNotFoundError(err)) {
        setActivity(null)
        setNotFound(true)
        setError(null)
      } else {
        setError(err)
      }
    } finally {
      setLoaded(true)
    }
  }, [id])

  useEffect(() => {
    setActivity(null)
    setNotFound(false)
    setError(null)
    setLoaded(false)
    void load()
  }, [load])

  async function update(body: ActivityRequest) {
    if (id === null) return
    await activitiesApi.update(id, body)
    setEditing(false)
    await load()
  }

  if (id === null) {
    return (
      <>
        <BackLink />
        <p>{t('workouts.notFound')}</p>
      </>
    )
  }

  if (!loaded) return <BackLink />

  if (notFound || (activity !== null && !isWorkoutPageType(activity.activityType))) {
    return (
      <>
        <BackLink />
        <p>{t('workouts.notFound')}</p>
      </>
    )
  }

  if (activity === null) {
    return (
      <>
        <BackLink />
        <ErrorMessage error={error} />
      </>
    )
  }

  const exercises = activity.details?.exerciseList ?? []

  return (
    <>
      <BackLink />
      <ErrorMessage error={error} />
      <header className="page-header">
        <div>
          <div className="page-kicker">{formatWorkoutWhen(activity.startedAt, activity.duration)}</div>
          <h1>{t('workouts.detailTitle')}</h1>
        </div>
        <Button onClick={() => setEditing(true)}>{t('workouts.editShort')}</Button>
      </header>
      {activity.notes && <p className="workout-notes">{activity.notes}</p>}
      <div className="workout-strip">
        <div className="stat-block">
          <span className="stat">
            {activity.duration === null ? '—' : Math.round(durationValue ?? 0)}
            {activity.duration !== null && <span className="stat-unit">{t('workouts.unit.min')}</span>}
          </span>
          <span className="stat-label">{t('workouts.stat.duration')}</span>
        </div>
        <div className="stat-block">
          <span className="stat">{Math.round(exercisesValue ?? 0)}</span>
          <span className="stat-label">{t('workouts.exercises.title')}</span>
        </div>
        <div className="stat-block">
          <span className="stat">{Math.round(setsValue ?? 0)}</span>
          <span className="stat-label">{t('workouts.stat.sets')}</span>
        </div>
        <div className="stat-block">
          <span className="stat">
            {formatVolume(volumeValue ?? 0)}
            <span className="stat-unit">{t('workouts.unit.kg')}</span>
          </span>
          <span className="stat-label">{t('workouts.stat.volume')}</span>
        </div>
      </div>
      {exercises.length === 0 ? (
        <span className="muted">{t('workouts.exercises.empty')}</span>
      ) : (
        <div className="stack">
          {exercises.map((exercise, index) => {
            const target = formatTarget(exercise)
            const sets = exercise.workoutSetList ?? []
            return (
              <article
                key={index}
                className="exercise-card m-rise workout-card-hover"
                style={{ animationDelay: `${staggerDelay(index, { baseMs: 180, stepMs: 60, maxMs: 900 })}ms` }}
              >
                <div className="exercise-card-index">{formatExerciseIndex(index)}</div>
                <div className="exercise-card-body">
                  <strong>
                    {exercise.videoUrl ? (
                      <a href={exercise.videoUrl} target="_blank" rel="noreferrer">
                        {exercise.name}
                      </a>
                    ) : (
                      exercise.name
                    )}
                  </strong>
                  {target && <div className="muted">{target}</div>}
                  {sets.length > 0 && (
                    <div className="sets">
                      {sets.map((set, setIndex) => (
                        <Tag key={setIndex} variant="filled">
                          {formatSetChip(set)}
                        </Tag>
                      ))}
                    </div>
                  )}
                  {exercise.comment && <div className="muted">{exercise.comment}</div>}
                </div>
              </article>
            )
          })}
        </div>
      )}
      <div>
        <h3 className="subhead">{t('workouts.media.title')}</h3>
        <ActivityMedia activityId={activity.id} editable />
      </div>
      <Modal
        open={editing}
        title={t('workouts.edit')}
        onCancel={() => setEditing(false)}
        footer={null}
        destroyOnHidden
        width={640}
      >
        <ActivityForm key={activity.id} initial={activity} onSubmit={update} onCancel={() => setEditing(false)} />
      </Modal>
    </>
  )
}

import { useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { Button } from 'antd'
import { DeleteOutlined, DownOutlined, EditOutlined, UpOutlined } from '@ant-design/icons'
import type { ActivityResponse } from '../api/types'
import { ActivityMedia } from './ActivityMedia'
import { ExerciseDetails } from './ExerciseDetails'
import { useLanguage } from '../i18n/LanguageContext'
import { exerciseCount } from '../lib/details'
import { formatDuration } from '../lib/duration'
import { ACTIVITY_LABELS, formatDay, formatWeekdayTime } from '../lib/labels'
import { staggerDelay } from '../lib/motion'
import { activityPath } from '../lib/routes'

interface Props {
  activities: ActivityResponse[]
  onEdit?: (activity: ActivityResponse) => void
  onDelete?: (activity: ActivityResponse) => void
  linkWeights?: boolean
}

function summaryOf(activity: ActivityResponse): string {
  const names = (activity.details?.exerciseList ?? []).map((exercise) => exercise.name)
  if (names.length > 0) return names.join(' · ')
  return activity.notes ?? 'No details'
}

function titleOf(activity: ActivityResponse): string {
  const label = ACTIVITY_LABELS[activity.activityType]
  return activity.duration === null ? label : `${label} · ${formatDuration(activity.duration)}`
}

export function ActivityList({ activities, onEdit, onDelete, linkWeights }: Props) {
  useLanguage()
  const [expanded, setExpanded] = useState<ReadonlySet<number>>(new Set())
  const delays = useRef(new Map<number, number>())

  function toggle(id: number) {
    setExpanded((current) => {
      const next = new Set(current)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  if (activities.length === 0) return <div className="empty">No workouts yet.</div>

  return (
    <div className="stack">
      {activities.map((a, index) => {
        let delay = delays.current.get(a.id)
        if (delay === undefined) {
          delay = staggerDelay(index)
          delays.current.set(a.id, delay)
        }
        const linked = Boolean(linkWeights) && a.activityType === 'WEIGHTS'
        const open = !linked && expanded.has(a.id)
        const rowContent = (
          <>
            <span>
              <span className="workout-day">{formatDay(a.startedAt)}</span>
              <br />
              <span className="workout-weekday">{formatWeekdayTime(a.startedAt)}</span>
            </span>
            <span style={{ minWidth: 0 }}>
              <span className="workout-title">{titleOf(a)}</span>
              <span className="workout-summary">{summaryOf(a)}</span>
            </span>
          </>
        )
        return (
          <article key={a.id} className="workout m-rise m-hover-row" style={{ animationDelay: `${delay}ms` }}>
            <div className="workout-head">
              {linked ? (
                <Link to={activityPath(a.id)} className="workout-toggle">
                  {rowContent}
                </Link>
              ) : (
                <button
                  type="button"
                  className="workout-toggle"
                  onClick={() => toggle(a.id)}
                  aria-expanded={open}
                >
                  {rowContent}
                  <span className="muted" aria-hidden="true">
                    {open ? <UpOutlined /> : <DownOutlined />}
                  </span>
                </button>
              )}
              {(onEdit || onDelete) && (
                <div className="workout-actions">
                  {onEdit && (
                    <Button type="text" aria-label="Edit workout" icon={<EditOutlined />} onClick={() => onEdit(a)} />
                  )}
                  {onDelete && (
                    <Button
                      type="text"
                      danger
                      aria-label="Delete workout"
                      icon={<DeleteOutlined />}
                      onClick={() => onDelete(a)}
                    />
                  )}
                </div>
              )}
            </div>
            {open && (
              <div className="workout-body m-fade">
                {a.notes && (
                  <div>
                    <h3 className="subhead">Notes</h3>
                    {a.notes}
                  </div>
                )}
                <div>
                  <h3 className="subhead">Exercises{exerciseCount(a.details) > 0 ? ` (${exerciseCount(a.details)})` : ''}</h3>
                  <ExerciseDetails details={a.details} />
                </div>
                <div>
                  <h3 className="subhead">Media</h3>
                  <ActivityMedia activityId={a.id} editable={Boolean(onEdit)} />
                </div>
              </div>
            )}
          </article>
        )
      })}
    </div>
  )
}

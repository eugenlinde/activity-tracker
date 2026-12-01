import { useEffect, useState } from 'react'
import { Button, Segmented } from 'antd'
import { EditOutlined, PlusOutlined } from '@ant-design/icons'
import { stepsApi } from '../api/steps'
import type { StepsEntry } from '../api/types'
import { useLanguage } from '../i18n/LanguageContext'
import { stepsCountText } from '../lib/dashboardText'
import { addDays, formatShortDate, todayIso } from '../lib/dates'
import { t } from '../lib/i18n'
import { buildStepsChart, formatSteps, STEPS_CHART, STEPS_GOAL, weeklyAverages } from '../lib/stepsChart'
import { staggerDelay } from '../lib/motion'
import { useCountUp } from '../lib/useCountUp'
import { palette } from '../theme'
import '../styles/charts.css'
import { DayEntryDialog } from './DayEntryDialog'
import { ErrorMessage } from './ErrorMessage'
import { StepsGoalDialog } from './StepsGoalDialog'

const LOADED_DAYS = 56
const BELOW_GOAL = '#3A414B'

export function StepsCard() {
  useLanguage()
  const [entries, setEntries] = useState<StepsEntry[] | null>(null)
  const [error, setError] = useState<unknown>(null)
  const [days, setDays] = useState(14)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [version, setVersion] = useState(0)
  const [goal, setGoal] = useState<number | null>(null)
  const [goalError, setGoalError] = useState<unknown>(null)
  const [goalDialogOpen, setGoalDialogOpen] = useState(false)

  const to = todayIso()
  const from = addDays(to, -(LOADED_DAYS - 1))

  useEffect(() => {
    let cancelled = false
    stepsApi
      .list(from, to)
      .then((list) => {
        if (cancelled) return
        setEntries(list)
        setError(null)
      })
      .catch((err) => {
        if (!cancelled) setError(err)
      })
    return () => {
      cancelled = true
    }
  }, [from, to, version])

  useEffect(() => {
    let cancelled = false
    stepsApi
      .goal()
      .then((saved) => {
        if (cancelled) return
        setGoal(saved.goal)
        setGoalError(null)
      })
      .catch((err) => {
        if (!cancelled) setGoalError(err)
      })
    return () => {
      cancelled = true
    }
  }, [])

  const activeGoal = goal ?? STEPS_GOAL
  const list = entries ?? []
  const chart = buildStepsChart(list, to, days, activeGoal)
  const averages = weeklyAverages(list, to)
  const rangeOptions = [
    { label: t('dashboard.steps.range.2weeks'), value: 14 },
    { label: t('dashboard.steps.range.8weeks'), value: 56 },
  ]
  const thisWeek = useCountUp(averages.thisWeek)
  const lastWeek = useCountUp(averages.lastWeek)

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>{t('dashboard.steps.title')}</h2>
        <Segmented
          size="small"
          options={rangeOptions}
          value={days}
          onChange={setDays}
          aria-label={t('dashboard.steps.range.label')}
        />
      </div>

      <div className="stat-row">
        <div className="stat-block">
          <div className="stat-label">{t('dashboard.steps.thisWeekAvg')}</div>
          <div className="stat">{formatSteps(thisWeek === null ? null : Math.round(thisWeek))}</div>
        </div>
        <div className="stat-block">
          <div className="stat-label">{t('dashboard.steps.lastWeekAvg')}</div>
          <div className="stat muted">{formatSteps(lastWeek === null ? null : Math.round(lastWeek))}</div>
        </div>
        <div className="stat-block">
          <div className="stat-label">{t('dashboard.steps.goal')}</div>
          <div className="stat muted">
            {formatSteps(activeGoal)}
            <Button
              type="text"
              size="small"
              icon={<EditOutlined />}
              aria-label={t('dashboard.steps.editGoal')}
              onClick={() => setGoalDialogOpen(true)}
            />
          </div>
        </div>
        <Button icon={<PlusOutlined />} onClick={() => setDialogOpen(true)} style={{ marginLeft: 'auto' }}>
          {t('dashboard.add')}
        </Button>
      </div>

      <ErrorMessage error={error} />
      <ErrorMessage error={goalError} />

      {entries !== null && chart.bars.length === 0 ? (
        <span className="muted">{t('dashboard.steps.empty')}</span>
      ) : (
        <>
          <svg
            viewBox={`0 0 ${STEPS_CHART.width} ${STEPS_CHART.height}`}
            style={{ width: '100%', height: 'auto', display: 'block' }}
            role="img"
            aria-label={t('dashboard.steps.chartLabel', { days, goal: formatSteps(activeGoal) })}
          >
            <line
              x1={STEPS_CHART.left}
              y1={STEPS_CHART.baseline}
              x2={STEPS_CHART.right}
              y2={STEPS_CHART.baseline}
              stroke={palette.borderSoft}
              strokeWidth="1"
            />
            <g key={days}>
              {chart.bars.map((bar, index) => (
                <rect
                  key={bar.date}
                  className="m-grow chart-bar"
                  style={{
                    animationDelay: `${staggerDelay(index, { baseMs: 250, stepMs: days === 14 ? 28 : 8, maxMs: 1200 })}ms`,
                  }}
                  x={bar.x}
                  y={bar.y}
                  width={bar.width}
                  height={bar.height}
                  rx="2"
                  fill={bar.reached ? palette.sage : BELOW_GOAL}
                >
                  <title>
                    {t('dashboard.chart.point', {
                      date: formatShortDate(bar.date),
                      value: stepsCountText(bar.steps),
                    })}
                  </title>
                </rect>
              ))}
            </g>
            <line
              className="m-fade"
              style={{ animationDelay: '0.8s' }}
              x1={STEPS_CHART.left}
              y1={chart.goalY}
              x2={STEPS_CHART.right}
              y2={chart.goalY}
              stroke={palette.muted}
              strokeWidth="1"
              strokeDasharray="4 4"
            />
          </svg>
          <div className="chart-axis">
            <span>{formatShortDate(addDays(to, -(days - 1)))}</span>
            <span className="legend">
              <span className="legend-swatch" style={{ background: palette.sage }} />
              {t('dashboard.steps.legend.reached')}
              <span className="legend-swatch" style={{ background: BELOW_GOAL }} />
              {t('dashboard.steps.legend.below')}
            </span>
            <span>{formatShortDate(to)}</span>
          </div>
        </>
      )}

      <StepsGoalDialog
        open={goalDialogOpen}
        goal={activeGoal}
        onClose={() => setGoalDialogOpen(false)}
        onSaved={setGoal}
      />

      <DayEntryDialog
        open={dialogOpen}
        title={t('dashboard.steps.addTitle')}
        valueLabel={t('dashboard.steps.valueLabel')}
        min={0}
        max={100000}
        step={1}
        inputMode="numeric"
        entries={list.map((entry) => ({ date: entry.date, value: entry.steps }))}
        describe={stepsCountText}
        onSave={stepsApi.save}
        onRemove={stepsApi.remove}
        onClose={() => setDialogOpen(false)}
        onChanged={() => setVersion((current) => current + 1)}
      />
    </section>
  )
}

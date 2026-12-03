import { useEffect, useState } from 'react'
import { Button, theme } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { weightsApi } from '../api/weights'
import type { WeightEntry } from '../api/types'
import { useLanguage } from '../i18n/LanguageContext'
import { addDays, formatShortDate, todayIso } from '../lib/dates'
import { t } from '../lib/i18n'
import { buildWeightChart, CHART, deltaDirection, formatDelta, formatKg } from '../lib/weightChart'
import { useCountUp } from '../lib/useCountUp'
import { palette } from '../theme'
import '../styles/charts.css'
import { ErrorMessage } from './ErrorMessage'
import { DayEntryDialog } from './DayEntryDialog'

const RANGE_DAYS = 84

export function WeightCard() {
  useLanguage()
  const { token } = theme.useToken()
  const [entries, setEntries] = useState<WeightEntry[] | null>(null)
  const [error, setError] = useState<unknown>(null)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [version, setVersion] = useState(0)

  const to = todayIso()
  const from = addDays(to, -RANGE_DAYS)

  useEffect(() => {
    let cancelled = false
    weightsApi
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

  const list = entries ?? []
  const chart = buildWeightChart(list, from, to)
  const first = list[0]
  const latest = list[list.length - 1]
  const counted = useCountUp(latest ? latest.weightKg : null, { from: first?.weightKg })
  const lastPoint = chart.points[chart.points.length - 1]
  const direction = latest ? deltaDirection(latest.weightKg - first.weightKg) : 'same'
  const deltaColor = direction === 'down' ? token.colorSuccess : direction === 'up' ? token.colorError : undefined

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>{t('dashboard.weight.title')}</h2>
        <span>{t('dashboard.last12Weeks')}</span>
      </div>

      <div className="stat-row">
        {latest ? (
          <>
            <span className="stat">
              {formatKg(counted ?? latest.weightKg)}
              <span className="stat-unit">{t('dashboard.weight.unit')}</span>
            </span>
            <span className="muted stat-date">{formatShortDate(latest.date)}</span>
            {list.length > 1 && (
              <span className={deltaColor ? undefined : 'muted'} style={deltaColor ? { color: deltaColor } : undefined}>
                {t('dashboard.weight.delta', {
                  delta: formatDelta(latest.weightKg - first.weightKg),
                  date: formatShortDate(first.date),
                  count: list.length,
                })}
              </span>
            )}
          </>
        ) : (
          <span className="muted">{entries === null ? t('dashboard.loading') : t('dashboard.weight.empty')}</span>
        )}
        <Button icon={<PlusOutlined />} onClick={() => setDialogOpen(true)} style={{ marginLeft: 'auto' }}>
          {t('dashboard.add')}
        </Button>
      </div>

      <ErrorMessage error={error} />

      {list.length > 0 && (
        <>
          <div className="chart-stack">
            <svg
              viewBox={`0 0 ${CHART.width} ${CHART.height}`}
              role="img"
              aria-label={t('dashboard.weight.chartLabel', { value: formatKg(latest.weightKg) })}
            >
              {[CHART.top, (CHART.top + CHART.bottom) / 2, CHART.bottom].map((y) => (
                <line key={y} x1={CHART.left} y1={y} x2={CHART.right} y2={y} stroke={palette.borderSoft} strokeWidth="1" />
              ))}
            </svg>
            <svg viewBox={`0 0 ${CHART.width} ${CHART.height}`} className="m-wipe">
              {chart.points.length > 1 && (
                <>
                  <path d={chart.area} fill={palette.sage} fillOpacity="0.08" />
                  <polyline
                    points={chart.line}
                    fill="none"
                    stroke={palette.sage}
                    strokeWidth="2.5"
                    strokeLinejoin="round"
                    strokeLinecap="round"
                  />
                </>
              )}
              {lastPoint && <circle className="m-halo" cx={lastPoint.x} cy={lastPoint.y} r="3.5" fill={palette.sage} />}
              {chart.points.map((point) => (
                <circle
                  key={point.entry.date}
                  className="chart-dot"
                  cx={point.x}
                  cy={point.y}
                  r="3.5"
                  fill={palette.ground}
                  stroke={palette.sage}
                  strokeWidth="2"
                >
                  <title>
                    {t('dashboard.chart.point', {
                      date: formatShortDate(point.entry.date),
                      value: t('dashboard.weight.value', { value: formatKg(point.entry.weightKg) }),
                    })}
                  </title>
                </circle>
              ))}
            </svg>
          </div>
          <div className="chart-axis">
            <span>{formatShortDate(from)}</span>
            <span>{formatShortDate(to)}</span>
          </div>
        </>
      )}

      <DayEntryDialog
        open={dialogOpen}
        title={t('dashboard.weight.addTitle')}
        valueLabel={t('dashboard.weight.valueLabel')}
        min={20}
        max={400}
        step={0.1}
        inputMode="decimal"
        entries={list.map((entry) => ({ date: entry.date, value: entry.weightKg }))}
        describe={(value) => t('dashboard.weight.value', { value: formatKg(value) })}
        onSave={weightsApi.save}
        onRemove={weightsApi.remove}
        onClose={() => setDialogOpen(false)}
        onChanged={() => setVersion((current) => current + 1)}
      />
    </section>
  )
}

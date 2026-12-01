import { AEROBIC_CHART, aerobicSummary, buildAerobicChart, weeklyTotals, type AerobicEntry } from '../lib/aerobic'
import { useLanguage } from '../i18n/LanguageContext'
import { formatShortDate } from '../lib/dates'
import { staggerDelay } from '../lib/motion'
import { useCountUp } from '../lib/useCountUp'
import { palette } from '../theme'
import '../styles/aerobic.css'

const OTHER_WEEKS = '#3A414B'

interface Props {
  entries: AerobicEntry[]
  today: string
  ready: boolean
}

export function AerobicWeeksCard({ entries, today, ready }: Props) {
  const { t } = useLanguage()
  const summary = aerobicSummary(entries, today)
  const thisWeekShown = useCountUp(summary.thisWeek)
  const averageShown = useCountUp(summary.average)
  const bestShown = useCountUp(summary.best)
  const bars = buildAerobicChart(weeklyTotals(entries, today))

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>{t('aerobic.weeks.title')}</h2>
        <span>{t('aerobic.weeks.range')}</span>
      </div>

      <div className="stat-row">
        <div className="stat-block">
          <div className="stat-label">{t('aerobic.weeks.thisWeek')}</div>
          <div className="stat">
            {Math.round(thisWeekShown ?? 0)}
            <span className="stat-unit">{t('aerobic.unit.min')}</span>
          </div>
        </div>
        <div className="stat-block">
          <div className="stat-label">{t('aerobic.weeks.average')}</div>
          <div className="stat muted">{Math.round(averageShown ?? 0)}</div>
        </div>
        <div className="stat-block">
          <div className="stat-label">{t('aerobic.weeks.best')}</div>
          <div className="stat muted">{Math.round(bestShown ?? 0)}</div>
        </div>
      </div>

      <svg
        viewBox={`0 0 ${AEROBIC_CHART.width} ${AEROBIC_CHART.height}`}
        style={{ width: '100%', height: 'auto', display: 'block' }}
        role="img"
        aria-label={t('aerobic.weeks.chartAria')}
      >
        <line
          x1={AEROBIC_CHART.left}
          y1={AEROBIC_CHART.baseline}
          x2={AEROBIC_CHART.right}
          y2={AEROBIC_CHART.baseline}
          stroke={palette.borderSoft}
          strokeWidth="1"
        />
        {bars.map((bar, index) => {
          const barDelay = staggerDelay(index, { baseMs: 200, stepMs: 60, maxMs: 900 })
          return (
            <g key={bar.monday}>
              {ready && (
                <rect
                  className="m-grow aerobic-bar"
                  style={{ animationDelay: `${barDelay}ms` }}
                  x={bar.x}
                  y={bar.y}
                  width={bar.width}
                  height={bar.height}
                  rx="2"
                  fill={bar.current ? palette.blue : OTHER_WEEKS}
                />
              )}
              {ready && (
                <text
                  className="m-fade aerobic-value"
                  style={{ animationDelay: `${barDelay + 350}ms` }}
                  x={bar.centerX}
                  y={bar.valueY}
                  textAnchor="middle"
                  fontSize="11"
                  fill={bar.current ? palette.text : palette.muted}
                >
                  {bar.minutes}
                </text>
              )}
              <text
                className="aerobic-date"
                x={bar.centerX}
                y={AEROBIC_CHART.labelY}
                textAnchor="middle"
                fontSize="11"
                fill={palette.muted}
              >
                {formatShortDate(bar.monday)}
              </text>
            </g>
          )
        })}
      </svg>
    </section>
  )
}

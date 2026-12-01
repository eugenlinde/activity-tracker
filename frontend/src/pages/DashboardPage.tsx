import { BodyFatCard } from '../components/BodyFatCard'
import { CalendarCard } from '../components/CalendarCard'
import { StepsCard } from '../components/StepsCard'
import { WeightCard } from '../components/WeightCard'
import { useLanguage } from '../i18n/LanguageContext'
import { formatLongToday } from '../lib/dates'

export function DashboardPage() {
  useLanguage()
  return (
    <>
      <header className="page-header">
        <div>
          <div className="page-kicker">{formatLongToday()}</div>
          <h1>Overview</h1>
        </div>
      </header>
      <div className="dashboard-grid m-stagger">
        <WeightCard />
        <BodyFatCard />
        <StepsCard />
        <CalendarCard />
      </div>
    </>
  )
}

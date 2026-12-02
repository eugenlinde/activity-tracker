import { Link } from 'react-router-dom'
import { useLanguage } from '../i18n/LanguageContext'
import { LOGIN_ROUTE } from '../lib/routes'
import '../styles/demo.css'

export function DemoBanner() {
  const { t } = useLanguage()
  return (
    <div className="demo-banner" role="note">
      <span>{t('common.demo.banner')}</span>
      <Link to={LOGIN_ROUTE}>{t('common.demo.signIn')}</Link>
    </div>
  )
}

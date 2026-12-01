import { Segmented } from 'antd'
import { useLanguage } from '../i18n/LanguageContext'
import type { Language } from '../lib/i18n'

export function LanguageSwitch() {
  const { language, setLanguage, t } = useLanguage()
  return (
    <Segmented<Language>
      size="small"
      aria-label={t('common.language.label')}
      options={[
        { label: 'ET', value: 'et' },
        { label: 'EN', value: 'en' },
      ]}
      value={language}
      onChange={setLanguage}
    />
  )
}

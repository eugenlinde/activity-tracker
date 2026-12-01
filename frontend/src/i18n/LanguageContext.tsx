import { createContext, useContext, useMemo, useSyncExternalStore, type ReactNode } from 'react'
import { ConfigProvider } from 'antd'
import enGB from 'antd/locale/en_GB'
import etEE from 'antd/locale/et_EE'
import { getLanguage, setLanguage, subscribeLanguage, t, type Language } from '../lib/i18n'

interface LanguageState {
  language: Language
  setLanguage: (language: Language) => void
  t: (key: string, params?: Record<string, string | number>) => string
}

const LanguageContext = createContext<LanguageState | null>(null)

export function LanguageProvider({ children }: { children: ReactNode }) {
  const language = useSyncExternalStore(subscribeLanguage, getLanguage)

  const value = useMemo(() => ({ language, setLanguage, t }), [language])

  return (
    <LanguageContext.Provider value={value}>
      <ConfigProvider locale={language === 'en' ? enGB : etEE}>{children}</ConfigProvider>
    </LanguageContext.Provider>
  )
}

export function useLanguage(): LanguageState {
  const ctx = useContext(LanguageContext)
  if (!ctx) throw new Error('useLanguage must be used within LanguageProvider')
  return ctx
}

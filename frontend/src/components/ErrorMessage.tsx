import { Alert } from 'antd'
import { ApiError } from '../api/client'
import { useLanguage } from '../i18n/LanguageContext'
import { t } from '../lib/i18n'

export function errorText(error: unknown): string {
  if (error instanceof ApiError) {
    const fields = error.validationErrors
    if (fields) {
      return Object.entries(fields)
        .map(([field, messages]) => `${field}: ${messages.join(', ')}`)
        .join('; ')
    }
    return error.message
  }
  if (error instanceof Error) return error.message
  return t('common.error.fallback')
}

export function ErrorMessage({ error }: { error: unknown }) {
  useLanguage()
  if (!error) return null
  return <Alert type="error" showIcon title={errorText(error)} />
}

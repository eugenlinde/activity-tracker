import { http, request } from './client'
import type { AppleHealthStatusResponse, AppleHealthTokenResponse } from './types'

async function shortcutNameAnswer(): Promise<string> {
  const response = await fetch('/apple-health-shortcut-name')
  if (!response.ok) return ''
  const answer = await response.text()
  return answer
}

export const appleHealthApi = {
  shortcutNameAnswer,
  status: () => http.get<AppleHealthStatusResponse>('/api/apple-health'),
  createToken: () => request<AppleHealthTokenResponse>('/api/apple-health/token', { method: 'POST' }),
  removeToken: () => http.delete('/api/apple-health/token'),
}

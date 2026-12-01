import { http, request } from './client'
import type { AppleHealthStatusResponse, AppleHealthTokenResponse } from './types'

export const appleHealthApi = {
  status: () => http.get<AppleHealthStatusResponse>('/api/apple-health'),
  createToken: () => request<AppleHealthTokenResponse>('/api/apple-health/token', { method: 'POST' }),
  removeToken: () => http.delete('/api/apple-health/token'),
}

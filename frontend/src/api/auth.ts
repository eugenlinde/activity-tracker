import { http } from './client'
import type { LoginRequest, LoginResponse } from './types'

export const authApi = {
  login: (body: LoginRequest) => http.post<LoginResponse>('/api/auth/login', body),
  demo: () => http.post<LoginResponse>('/api/auth/demo', undefined),
}

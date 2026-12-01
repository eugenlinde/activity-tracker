import { http } from './client'
import type { BodyFatEntry } from './types'

export const bodyFatApi = {
  list: (from: string, to: string) => http.get<BodyFatEntry[]>(`/api/body-fat?from=${from}&to=${to}`),
  save: (date: string, bodyFatPercent: number) =>
    http.put<BodyFatEntry>(`/api/body-fat/${date}`, { bodyFatPercent }),
  remove: (date: string) => http.delete(`/api/body-fat/${date}`),
}

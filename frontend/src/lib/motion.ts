export interface StaggerOptions {
  baseMs?: number
  stepMs?: number
  maxMs?: number
}

export function staggerDelay(index: number, options: StaggerOptions = {}): number {
  const { baseMs = 140, stepMs = 40, maxMs = 600 } = options
  const safeIndex = Math.max(0, index)
  return Math.min(maxMs, baseMs + safeIndex * stepMs)
}

export function easeOutCubic(progress: number): number {
  const p = Math.min(1, Math.max(0, progress))
  return 1 - Math.pow(1 - p, 3)
}

export function countUpValue(from: number, to: number, progress: number): number {
  if (progress >= 1) return to
  if (progress <= 0) return from
  return from + (to - from) * easeOutCubic(progress)
}

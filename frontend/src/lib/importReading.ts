export const MIN_READING_MS = 700

export function remainingReadingMs(
  startedAtMs: number,
  nowMs: number,
  minimumMs: number = MIN_READING_MS,
): number {
  const remaining = minimumMs - (nowMs - startedAtMs)
  return Math.min(minimumMs, Math.max(0, remaining))
}

export const SKELETON_ROWS: readonly (readonly [number, number])[] = [
  [34, 22],
  [26, 30],
  [40, 14],
  [30, 26],
  [22, 34],
  [36, 18],
]

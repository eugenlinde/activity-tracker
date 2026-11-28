import { useEffect, useRef, useState } from 'react'
import { countUpValue } from './motion'

export interface CountUpOptions {
  from?: number
  durationMs?: number
}

function prefersReducedMotion(): boolean {
  return (
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  )
}

export function useCountUp(target: number | null, options: CountUpOptions = {}): number | null {
  const { from = 0, durationMs = 900 } = options
  const shown = useRef<number | null>(null)
  const [, setTick] = useState(0)

  const immediate = target !== null && (durationMs <= 0 || prefersReducedMotion())

  useEffect(() => {
    if (target === null) {
      shown.current = null
      setTick((n) => n + 1)
      return
    }
    if (immediate) {
      shown.current = target
      setTick((n) => n + 1)
      return
    }
    const start = shown.current ?? from
    shown.current = start
    let startTime: number | null = null
    let frame = 0
    const step = (timestamp: number) => {
      if (startTime === null) startTime = timestamp
      const progress = Math.min(1, (timestamp - startTime) / durationMs)
      shown.current = countUpValue(start, target, progress)
      setTick((n) => n + 1)
      if (progress < 1) frame = requestAnimationFrame(step)
    }
    frame = requestAnimationFrame(step)
    return () => cancelAnimationFrame(frame)
  }, [target, from, durationMs, immediate])

  if (target === null) return null
  if (immediate) return target
  return shown.current ?? from
}

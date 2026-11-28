import { describe, expect, it } from 'vitest'
import { loginGridCells } from './loginGrid'

const cells = loginGridCells()
const at = (week: number, day: number) => cells[week * 7 + day]

describe('loginGridCells', () => {
  it('returns 84 cells in column order', () => {
    expect(cells).toHaveLength(84)
    cells.forEach((c, i) => {
      expect(c.week).toBe(Math.floor(i / 7))
      expect(c.day).toBe(i % 7)
    })
  })

  it('computes colour and delays of the first cells', () => {
    expect(at(0, 0)).toMatchObject({ color: '#22272E', enterDelayMs: 150, glowDelayMs: 2400 })
    expect(at(0, 1)).toMatchObject({ color: '#A8B9A3', enterDelayMs: 168, glowDelayMs: 2430 })
    expect(at(0, 2).color).toBe('#8DAACB')
  })

  it('leaves the gym exceptions plain', () => {
    expect(at(2, 5).color).toBe('#22272E')
    expect(at(7, 1).color).toBe('#22272E')
    expect(at(10, 3).color).toBe('#22272E')
  })

  it('leaves the aerobic exceptions plain', () => {
    expect(at(1, 2).color).toBe('#22272E')
    expect(at(0, 6).color).toBe('#22272E')
  })

  it('marks the future in the last week', () => {
    expect(at(11, 3).color).toBe('#A8B9A3')
    expect(at(11, 4).color).toBe('#1B1F25')
    expect(at(11, 5).color).toBe('#1B1F25')
    expect(at(11, 6).color).toBe('#1B1F25')
  })

  it('has the delays of the last cell', () => {
    expect(at(11, 6)).toMatchObject({ enterDelayMs: 863, glowDelayMs: 3790 })
  })

  it('has the expected totals', () => {
    const count = (color: string) => cells.filter((c) => c.color === color).length
    expect(count('#A8B9A3')).toBe(32)
    expect(count('#8DAACB')).toBe(15)
    expect(count('#1B1F25')).toBe(3)
    expect(count('#22272E')).toBe(34)
  })
})

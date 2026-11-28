export interface LoginGridCell {
  week: number
  day: number
  color: string
  enterDelayMs: number
  glowDelayMs: number
}

export function loginGridCells(): LoginGridCell[] {
  const cells: LoginGridCell[] = []
  for (let week = 0; week < 12; week++) {
    for (let day = 0; day < 7; day++) {
      const future = week === 11 && day > 3
      const gym = !future && (day === 1 || day === 3 || day === 5) && (week * 3 + day) % 11 !== 0
      const aerobic = !future && (day === 2 || day === 6) && (week + day) % 3 !== 0
      const color = gym ? '#A8B9A3' : aerobic ? '#8DAACB' : future ? '#1B1F25' : '#22272E'
      cells.push({
        week,
        day,
        color,
        enterDelayMs: 150 + week * 55 + day * 18,
        glowDelayMs: 2400 + week * 110 + day * 30,
      })
    }
  }
  return cells
}

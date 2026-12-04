import { describe, expect, it } from 'vitest'
import type { ClassificationPosition } from '../../api/types'
import { standingsWindow } from './standingsWindow'

const table = (count: number): ClassificationPosition[] =>
  Array.from({ length: count }, (_, i) => ({
    position: i + 1,
    teamId: i + 1,
    teamName: `Team ${i + 1}`,
    points: 0,
    matches: 0,
    wins: 0,
    draws: 0,
    losses: 0,
    goalsScored: 0,
    goalsReceived: 0,
  }))

const positionsOf = (rows: ClassificationPosition[]) => rows.map((row) => row.position)

describe('standingsWindow', () => {
  it('centres the window on a team in mid-table', () => {
    expect(positionsOf(standingsWindow(table(10), 5, 5))).toEqual([3, 4, 5, 6, 7])
  })

  it('stays at the top for a leader and at the bottom for the last team', () => {
    expect(positionsOf(standingsWindow(table(10), 1, 5))).toEqual([1, 2, 3, 4, 5])
    expect(positionsOf(standingsWindow(table(10), 2, 5))).toEqual([1, 2, 3, 4, 5])
    expect(positionsOf(standingsWindow(table(10), 10, 5))).toEqual([6, 7, 8, 9, 10])
  })

  it('shows the whole table when it is no longer than the window', () => {
    expect(positionsOf(standingsWindow(table(4), 2, 5))).toEqual([1, 2, 3, 4])
  })

  it('falls back to the top rows when the team is not in the table, and skips empty slots', () => {
    const rows = [...table(8), { ...table(1)[0], teamId: 0, position: 9 }]
    expect(positionsOf(standingsWindow(rows, 99, 5))).toEqual([1, 2, 3, 4, 5])
    expect(standingsWindow(rows, 99, 20)).toHaveLength(8)
  })
})

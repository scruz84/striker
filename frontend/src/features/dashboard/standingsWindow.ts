import type { ClassificationPosition } from '../../api/types'

/** The `size` consecutive rows of a classification that contain `teamId`, as close to centred on it
 * as the table's ends allow - the team two places off the top still sees the leaders, one near the
 * bottom sees the relegation battle. Without the team (not in this table) it is the top `size`.
 * Rows without a team (`teamId` 0, an unfilled slot) are ignored. */
export function standingsWindow(positions: ClassificationPosition[], teamId: number, size: number): ClassificationPosition[] {
  const rows = positions.filter((row) => row.teamId !== 0)
  const index = rows.findIndex((row) => row.teamId === teamId)
  if (index < 0 || rows.length <= size) {
    return rows.slice(0, size)
  }
  const start = Math.min(Math.max(index - Math.floor(size / 2), 0), rows.length - size)
  return rows.slice(start, start + size)
}

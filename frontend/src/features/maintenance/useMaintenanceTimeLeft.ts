import type { MaintenanceStatus } from '../../api/types'
import { useNow } from '../../utils/useNow'

/** Whole minutes left of a maintenance, rounded up, `readAt` being when `status` was received. 0 once
 * the set time has passed. Counts from the server's seconds left, so a wrong local clock is harmless. */
export function useMaintenanceTimeLeft(status: MaintenanceStatus, readAt: number): number {
  const now = useNow(5_000)
  const secondsLeft = status.secondsLeft - Math.max(0, now - readAt) / 1000
  return status.overdue ? 0 : Math.max(0, Math.ceil(secondsLeft / 60))
}

/** Whether a player passes the market's minimum experience and minimum leadership filters. An empty
 * minimum is no filter. A leadership of 0 (hidden, or a player of another club who is not listed)
 * never passes a minimum above 0. */
export function matchesExperienceLeadership(
  player: { experience?: number; leadership?: number },
  minExperience: string,
  minLeadership: string,
): boolean {
  if (minExperience && (player.experience ?? 0) < Number(minExperience)) return false
  if (minLeadership && (player.leadership ?? 0) < Number(minLeadership)) return false
  return true
}

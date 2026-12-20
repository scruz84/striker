import { useTheme } from '@mui/material/styles'
import useMediaQuery from '@mui/material/useMediaQuery'

/** True from `md` (900px): the match pages swap the phone's roomy cards for the compact desktop ones
 * (one-row scoreboard, one-line rating rows, single-line zone duel). A phone and a portrait tablet keep
 * the layout they have always had. */
export function useCompactMatch(): boolean {
  return useMediaQuery(useTheme().breakpoints.up('md'))
}

/** The window width from which a live match is laid out in two columns (pitch and zone duel on the left,
 * the report on the right). The standard navigation drawer takes 256px from 1200px up, so 1400px leaves
 * about 1100px of content - the least the landscape pitch needs next to a 5/12 report column. */
export const TWO_COLUMN_MATCH_MIN_WIDTH = 1400

export function useTwoColumnMatch(): boolean {
  return useMediaQuery(`(min-width:${TWO_COLUMN_MATCH_MIN_WIDTH}px)`)
}

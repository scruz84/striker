import Grid from '@mui/material/Grid'
import { DESKTOP_HEADER_HEIGHT } from '../../app/navigation'
import { MatchEventsReport, MatchStatsSummary } from './MatchEventsReport'
import { useCompactMatch } from './matchLayout'
import type { MatchView } from './matchViewModel'

// A finished match's narrative report - just MatchEventsReport fed from the shared match view
// (weather flavor plus the "full time" closing line, both only available/meaningful once the match is
// actually over). See MatchEventsReport for the shared live/finished rendering. From `md` the box-score
// summary moves to a column beside the narration (which would otherwise run the whole window's width).
export function MatchReportTab({ match }: { match: MatchView }) {
  const compact = useCompactMatch()
  const events = match.events ?? []
  const report = (
    <MatchEventsReport
      events={events}
      instants={match.matchInstants ?? undefined}
      homeId={match.homeId}
      homeName={match.homeName}
      awayId={match.awayId}
      awayName={match.awayName}
      weather={match.weather}
      attendance={match.attendance}
      refereeName={match.refereeName}
      assistant1Name={match.assistant1Name}
      assistant2Name={match.assistant2Name}
      matchKey={match.matchDate}
      final
      hideSummary={compact}
    />
  )
  if (!compact) {
    return report
  }
  return (
    <Grid container spacing={3}>
      <Grid size={8}>{report}</Grid>
      <Grid size={4} sx={{ position: 'sticky', top: DESKTOP_HEADER_HEIGHT + 16, alignSelf: 'flex-start' }}>
        <MatchStatsSummary
          events={events}
          instants={match.matchInstants ?? undefined}
          homeId={match.homeId}
          homeName={match.homeName}
          awayId={match.awayId}
          awayName={match.awayName}
        />
      </Grid>
    </Grid>
  )
}

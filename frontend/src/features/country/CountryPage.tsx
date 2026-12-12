import PublicOffIcon from '@mui/icons-material/PublicOffOutlined'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Chip from '@mui/material/Chip'
import Grid from '@mui/material/Grid'
import Skeleton from '@mui/material/Skeleton'
import Stack from '@mui/material/Stack'
import Tab from '@mui/material/Tab'
import Tabs from '@mui/material/Tabs'
import Typography from '@mui/material/Typography'
import { useTheme } from '@mui/material/styles'
import useMediaQuery from '@mui/material/useMediaQuery'
import { Link as RouterLink, useParams, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { ApiError } from '../../api/client'
import { useCountryOverview } from '../../api/hooks'
import { COUNTRY_NAME_KEYS, type CountryOverview } from '../../api/types'
import { regionForCountry } from '../../components/avatar/traits'
import { CountryFlag } from '../../components/CountryFlag'
import { EmptyState } from '../../components/EmptyState'
import { COUNTRY_TABS, countryTab, topFlight, type CountryTab } from './countryPage'
import {
  CountryHistorySection,
  CountryLeadersSection,
  CountryMarketSection,
  DivisionsSection,
  HumanClubsSection,
  NationalPlayersSection,
  NationalTeamSection,
  TopFlightSection,
} from './CountrySections'

/** `/country/:code`: a country's football this season - top flight, players, national team,
 * history, market and its clubs (openspec country-page). Phones get four tabs (kept in ?tab=);
 * from md up every section shows on one two-column page. */
export function CountryPage() {
  const { t } = useTranslation()
  const theme = useTheme()
  const isDesktop = useMediaQuery(theme.breakpoints.up('md'))
  const { code } = useParams<{ code: string }>()
  const known = !!code && !!COUNTRY_NAME_KEYS[code]
  const { data: overview, isLoading, isError, error, refetch } = useCountryOverview(known ? code : undefined)
  const [searchParams, setSearchParams] = useSearchParams()
  const tab = countryTab(searchParams.get('tab'))

  // Only the backend saying so (400 invalid, 404 not active) means "not found"; any other failure
  // (a 500, a dropped connection, an expired session) is a load error to retry, not a missing country.
  const missing = !known || (error instanceof ApiError && (error.status === 400 || error.status === 404))
  if (!missing && isError) {
    return (
      <EmptyState
        icon={<PublicOffIcon fontSize="inherit" />}
        title={t('country.loadError.title')}
        text={t('country.loadError.text')}
        action={
          <Button variant="outlined" onClick={() => void refetch()}>
            {t('common.tryAgain')}
          </Button>
        }
      />
    )
  }
  if (missing || isError || (!isLoading && !overview)) {
    return (
      <EmptyState
        icon={<PublicOffIcon fontSize="inherit" />}
        title={t('country.notFound.title')}
        text={t('country.notFound.text')}
        action={
          <Button component={RouterLink} to="/leagues" variant="outlined">
            {t('country.notFound.back')}
          </Button>
        }
      />
    )
  }
  if (isLoading || !overview) {
    return <Skeleton variant="rectangular" height={400} sx={{ borderRadius: 2 }} />
  }

  const header = <CountryHeader overview={overview} />
  const standings = <TopFlightSection leagues={topFlight(overview.leagues)} />
  const leaders = <CountryLeadersSection code={overview.country} />
  const nationals = <NationalPlayersSection code={overview.country} />
  const nationalTeam = <NationalTeamSection nationalTeam={overview.nationalTeam} />
  const history = <CountryHistorySection overview={overview} />
  const market = <CountryMarketSection code={overview.country} overview={overview} />
  const humanClubs = <HumanClubsSection clubs={overview.humanClubs} />
  const divisions = <DivisionsSection leagues={overview.leagues} />

  if (isDesktop) {
    return (
      <Box>
        {header}
        <Grid container spacing={2}>
          <Grid size={{ md: 7, lg: 8 }}>
            <Stack spacing={2}>
              {standings}
              {leaders}
              {nationals}
            </Stack>
          </Grid>
          <Grid size={{ md: 5, lg: 4 }}>
            <Stack spacing={2}>
              {nationalTeam}
              {history}
              {market}
              {humanClubs}
              {divisions}
            </Stack>
          </Grid>
        </Grid>
      </Box>
    )
  }

  const selectTab = (value: CountryTab) => {
    const next = new URLSearchParams(searchParams)
    if (value === 'summary') next.delete('tab')
    else next.set('tab', value)
    setSearchParams(next, { replace: true })
  }

  return (
    <Box>
      {header}
      <Tabs
        value={tab}
        onChange={(_event, value: CountryTab) => selectTab(value)}
        variant="fullWidth"
        sx={{ mb: 2, borderBottom: 1, borderColor: 'divider' }}
      >
        {/* Four tabs share 328px at 360px wide: drop MUI's 90px minWidth and trim the padding. */}
        {COUNTRY_TABS.map((value) => (
          <Tab key={value} value={value} label={t(`country.tabs.${value}`)} sx={{ minWidth: 0, minHeight: 48, px: 1 }} />
        ))}
      </Tabs>
      <Stack spacing={2}>
        {tab === 'summary' && (
          <>
            {nationalTeam}
            {humanClubs}
            {divisions}
          </>
        )}
        {tab === 'table' && standings}
        {tab === 'players' && (
          <>
            {leaders}
            {nationals}
          </>
        )}
        {tab === 'history' && (
          <>
            {history}
            {market}
          </>
        )}
      </Stack>
    </Box>
  )
}

function CountryHeader({ overview }: { overview: CountryOverview }) {
  const { t } = useTranslation()
  const name = t(COUNTRY_NAME_KEYS[overview.country])
  const { counts } = overview
  return (
    <Stack spacing={1} sx={{ mb: 2 }}>
      <Stack direction="row" spacing={1.5} sx={{ alignItems: 'center', minWidth: 0 }}>
        <CountryFlag code={overview.country} height={36} decorative />
        <Box sx={{ minWidth: 0 }}>
          <Typography
            variant="pageTitle"
            component="h1"
            noWrap
            title={name}
            sx={{ fontSize: { xs: '1.375rem', sm: '1.625rem', md: '1.875rem' }, lineHeight: 1.25 }}
          >
            {name}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {t(`nationalTeams.regions.${regionForCountry(overview.country)}`)} · {t('country.header.season', { season: overview.season })}
          </Typography>
        </Box>
      </Stack>
      <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 0.75 }}>
        <Chip size="small" label={t('country.header.divisions', { count: counts.divisions })} />
        <Chip size="small" label={t('country.header.clubs', { count: counts.clubs })} />
        <Chip size="small" label={t('country.header.humanClubs', { count: counts.humanClubs })} />
        <Chip size="small" label={t('country.header.players', { count: counts.players })} />
      </Stack>
    </Stack>
  )
}

import { useState } from 'react'
import SearchIcon from '@mui/icons-material/Search'
import Box from '@mui/material/Box'
import InputAdornment from '@mui/material/InputAdornment'
import Paper from '@mui/material/Paper'
import Skeleton from '@mui/material/Skeleton'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'
import Typography from '@mui/material/Typography'
import { Link as RouterLink } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useLeagueDirectory } from '../../api/hooks'
import { CountryFlag } from '../../components/CountryFlag'
import { EmptyState } from '../../components/EmptyState'
import { PageHeader } from '../../components/PageHeader'
import { useSortedCountries } from '../../utils/countryOrder'
import { groupCountriesByRegion } from './countryPage'

/** `/leagues`: every active country of the game world, grouped by region and searchable, each
 * opening its country page (openspec country-page "Country index"). */
export function CountryIndexPage() {
  const { t } = useTranslation()
  const { data: directory, isLoading } = useLeagueDirectory()
  const [query, setQuery] = useState('')
  const { sorted, countryName } = useSortedCountries(directory, (entry) => entry.country)

  if (isLoading || !directory || !sorted) {
    return <Skeleton variant="rectangular" height={300} sx={{ borderRadius: 2 }} />
  }
  if (directory.length === 0) {
    return <EmptyState title={t('leagues.none')} />
  }

  const groups = groupCountriesByRegion(
    sorted.map((entry) => entry.country),
    countryName,
    query,
  )
  const divisions = new Map(directory.map((entry) => [entry.country, entry.leagues.length]))

  return (
    <Stack spacing={2}>
      <PageHeader title={t('leagues.title')} subtitle={t('leagues.subtitle')} />
      <TextField
        value={query}
        onChange={(event) => setQuery(event.target.value)}
        placeholder={t('leagues.search')}
        size="small"
        fullWidth
        slotProps={{
          htmlInput: { 'aria-label': t('leagues.search') },
          input: {
            startAdornment: (
              <InputAdornment position="start">
                <SearchIcon fontSize="small" />
              </InputAdornment>
            ),
          },
        }}
      />
      {groups.length === 0 ? (
        <EmptyState compact title={t('leagues.noMatch')} />
      ) : (
        groups.map((group) => (
          <Box key={group.region} component="section" aria-label={t(`nationalTeams.regions.${group.region}`)}>
            <Typography variant="subtitle2" component="h2" sx={{ fontWeight: 700, mb: 1 }}>
              {t(`nationalTeams.regions.${group.region}`)}
            </Typography>
            <Box
              sx={{
                display: 'grid',
                gridTemplateColumns: { xs: 'repeat(2, minmax(0, 1fr))', sm: 'repeat(3, minmax(0, 1fr))', md: 'repeat(4, minmax(0, 1fr))' },
                gap: 1,
              }}
            >
              {group.codes.map((code) => (
                <Paper
                  key={code}
                  variant="outlined"
                  component={RouterLink}
                  to={`/country/${code}`}
                  data-testid="country-index-entry"
                  sx={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: 1,
                    minHeight: 48,
                    px: 1.5,
                    py: 1,
                    textDecoration: 'none',
                    color: 'inherit',
                    minWidth: 0,
                    '&:hover': { bgcolor: 'action.hover' },
                  }}
                >
                  <CountryFlag code={code} height={18} decorative />
                  <Box sx={{ minWidth: 0 }}>
                    <Typography variant="body2" noWrap sx={{ fontWeight: 600 }}>
                      {countryName(code)}
                    </Typography>
                    <Typography variant="caption" color="text.secondary" noWrap component="div">
                      {t('leagues.divisions', { count: divisions.get(code) ?? 0 })}
                    </Typography>
                  </Box>
                </Paper>
              ))}
            </Box>
          </Box>
        ))
      )}
    </Stack>
  )
}

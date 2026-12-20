import { createContext, useContext, useState, type ReactNode } from 'react'
import ArrowDownwardIcon from '@mui/icons-material/ArrowDownward'
import ArrowUpwardIcon from '@mui/icons-material/ArrowUpward'
import TuneIcon from '@mui/icons-material/Tune'
import Badge from '@mui/material/Badge'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Chip from '@mui/material/Chip'
import FormControl from '@mui/material/FormControl'
import IconButton from '@mui/material/IconButton'
import InputLabel from '@mui/material/InputLabel'
import Link from '@mui/material/Link'
import MenuItem from '@mui/material/MenuItem'
import Paper from '@mui/material/Paper'
import Select, { type SelectChangeEvent } from '@mui/material/Select'
import Stack from '@mui/material/Stack'
import TableSortLabel from '@mui/material/TableSortLabel'
import TextField from '@mui/material/TextField'
import ToggleButton from '@mui/material/ToggleButton'
import ToggleButtonGroup from '@mui/material/ToggleButtonGroup'
import Tooltip from '@mui/material/Tooltip'
import Typography from '@mui/material/Typography'
import { useTheme } from '@mui/material/styles'
import useMediaQuery from '@mui/material/useMediaQuery'
import { Link as RouterLink, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import {
  POSITION_DEFENSE,
  POSITION_GOALKEEPER,
  POSITION_MIDFIELD,
  POSITION_SHORT_LABEL_KEYS,
  POSITION_STRIKER,
  type Player,
  type Specialty,
} from '../../api/types'
import { BottomSheet } from '../../components/m3/BottomSheet'
import { SideSheet } from '../../components/m3/SideSheet'
import { NumberField } from '../../components/NumberField'
import { SkillChipsRow } from '../../components/SkillChipsRow'
import { SpecialtyChip } from '../../components/SpecialtyChip'
import { CountryFlag } from '../../components/CountryFlag'
import { WatchToggle } from '../../components/WatchToggle'
import { isLastSeason } from '../../utils/contractTerms'
import { SPECIALTIES, SPECIALTY_KEYS } from '../../utils/specialties'
import { formatCurrency } from '../../utils/formatCurrency'
import { SKILL_FIELDS, SKILL_LABEL_KEYS, bestCorePosition, overallRating, ratingTierColor } from '../../utils/playerRating'

export type SortDirection = 'asc' | 'desc'

/** One way to order a market list. `column` says where its figure shows in the desktop list, so its
 * header can be clicked there: the player column (default) or the price column. */
export interface SortOption<T extends string> {
  value: T
  label: string
  column?: 'player' | 'price'
}

/** A market list's current order and how to change it (shared by SortControl and the desktop header). */
export interface ListSort<T extends string> {
  value: T
  onChange: (value: T) => void
  direction: SortDirection
  onToggleDirection: () => void
  options: SortOption<T>[]
}

/** Whether the market lays its lists out for a wide window (`md` and up). Below that every tab keeps
 * the phone layout: one ListingCard per player. */
export function useIsDesktop() {
  const theme = useTheme()
  return useMediaQuery(theme.breakpoints.up('md'), { noSsr: true })
}

// Set by RowList on desktop to the list's fallback column widths (see ListRow), so every card inside
// renders as a compact row of its grid instead; null everywhere else.
const RowLayoutContext = createContext<string | null>(null)

/** Whether this card is inside a desktop RowList, and so should render as a ListRow. */
export function useRowLayout() {
  return useContext(RowLayoutContext) !== null
}

// The four core positions bestCorePosition ever returns - offered, in this order, by the
// market's "search by suggested position" filter on every browsable listing tab.
export const CORE_POSITIONS = [POSITION_GOALKEEPER, POSITION_DEFENSE, POSITION_MIDFIELD, POSITION_STRIKER]

// usePersistedFilter keeps one search-bar field in the page's URL query string instead of plain
// component state. Every listing card links to that player's own page (PlayerCell/ListingCard),
// and clicking "back" from there remounts this whole tab fresh - a plain useState would lose
// whatever was typed/selected the instant that happens, since nothing survives the remount except
// what's in the URL the browser is navigating back to. Writes replace the current history entry
// (rather than pushing a new one), so typing in a filter field doesn't turn every keystroke into
// its own "back" stop - only the final state before navigating away ends up in the URL.
export function usePersistedFilter<T extends string>(key: string, defaultValue: T): [T, (value: T) => void] {
  const [searchParams, setSearchParams] = useSearchParams()
  const value = (searchParams.get(key) as T | null) ?? defaultValue
  const setValue = (next: T) => {
    setSearchParams(
      (prev) => {
        const params = new URLSearchParams(prev)
        if (next === defaultValue) {
          params.delete(key)
        } else {
          params.set(key, next)
        }
        return params
      },
      { replace: true },
    )
  }
  return [value, setValue]
}

// A player's name (shown in full, wrapping onto a second line rather than being cut to "Lucio
// Jose…") plus two quick-reference badges - their suggested position (see bestCorePosition) and
// average skill rating - so browsing a listing doesn't require opening each player's profile just
// to see roughly what they're worth. formerClub renders as a caption underneath, for a free agent
// who was recently released (see FreeAgentListing).
export function PlayerCell({ player, formerClub }: { player: Player; formerClub?: string }) {
  const { t } = useTranslation()
  const theme = useTheme()
  const rating = overallRating(player)
  return (
    <Stack spacing={0.125} sx={{ minWidth: 0, flex: 1 }}>
      <Stack direction="row" spacing={0.75} sx={{ alignItems: 'flex-start' }}>
        <Box component="span" sx={{ flexShrink: 0, lineHeight: 1.4, pt: 0.25 }}>
          <CountryFlag code={player.birthCountry} height={14} />
        </Box>
        <Link
          component={RouterLink}
          to={`/player/${player.id}`}
          underline="hover"
          color="inherit"
          sx={{ flex: '1 1 auto', minWidth: 0, fontWeight: 600, overflowWrap: 'anywhere', lineHeight: 1.4 }}
        >
          {player.firstName} {player.lastName}
        </Link>
        <Chip
          size="small"
          variant="outlined"
          translate="no"
          className="notranslate"
          label={t(POSITION_SHORT_LABEL_KEYS[bestCorePosition(player)])}
          sx={{ height: 20, flexShrink: 0 }}
        />
        <Typography variant="subtitle2" sx={{ fontWeight: 700, flexShrink: 0, color: ratingTierColor(rating, theme.palette) }}>
          {rating}
        </Typography>
      </Stack>
      {formerClub && (
        <Typography variant="caption" color="text.secondary">
          {formerClub}
        </Typography>
      )}
    </Stack>
  )
}

// A "·" separator for the meta line under a listing card's skill strip - plain text items are
// passed as children rather than a join() on strings so callers can mix in links (TeamNameLink)
// and translated fragments freely.
export function MetaDot() {
  return (
    <Typography component="span" variant="caption" color="text.secondary" sx={{ opacity: 0.6 }}>
      ·
    </Typography>
  )
}

/** A labelled figure ("Edad 22") for the meta line - every number carries its label. */
export function MetaItem({ children }: { children: ReactNode }) {
  return (
    <Typography variant="caption" color="text.secondary">
      {children}
    </Typography>
  )
}

// The listing card every browsable market tab renders one of per row. Top to bottom: who (full
// name, position, rating), the skill strip, a labelled meta line, then a bottom row with the
// price on the left and the actions on the right at a comfortable 44px height - so every
// attribute is visible at every viewport width, without a table's columns disappearing on mobile.
interface ListingCardProps {
  player: Player
  formerClub?: string
  badge?: ReactNode
  meta?: ReactNode
  priceLabel: string
  priceValue: ReactNode
  /** "Salario 206 €/partido" - on the left of the bottom row, under the price. */
  salary?: ReactNode
  extra?: ReactNode
  actions: ReactNode
}

// Inside a desktop ListingList the same card renders as a ListingRow instead.
export function ListingCard(props: ListingCardProps) {
  const asRow = useRowLayout()
  return asRow ? <ListingRow {...props} /> : <ListingCardStacked {...props} />
}

function ListingCardStacked({ player, formerClub, badge, meta, priceLabel, priceValue, salary, extra, actions }: ListingCardProps) {
  return (
    <Paper variant="outlined" sx={{ p: 1.5 }}>
      <Stack direction="row" spacing={0.75} sx={{ alignItems: 'flex-start' }}>
        <PlayerCell player={player} formerClub={formerClub} />
        {badge}
        {/* The follow star sits in the header, beside the rating - in the bottom row it squeezed the
            price column and ended up drawn over the price. Renders nothing for your own players. The
            box is one name-line tall so the 44px touch target overflows it evenly instead of pushing
            the skill strip down (Stack resets child margins, so negative margins don't work here). */}
        <Box sx={{ display: 'flex', alignItems: 'center', height: '1.4em', flexShrink: 0, position: 'relative', left: 8 }}>
          <WatchToggle player={player} size="small" />
        </Box>
      </Stack>
      <SkillChipsRow player={player} />
      {player.specialty ? (
        <Box sx={{ mt: 0.75 }}>
          <SpecialtyChip specialty={player.specialty} />
        </Box>
      ) : null}
      {meta && (
        <Stack direction="row" spacing={0.75} sx={{ flexWrap: 'wrap', alignItems: 'center', rowGap: 0.25, mt: 0.75 }}>
          {meta}
        </Stack>
      )}
      <ContractMeta player={player} />
      {extra}
      <Stack
        direction="row"
        spacing={1}
        useFlexGap
        sx={{ alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', mt: 1 }}
      >
        <Box sx={{ flexShrink: 0 }}>
          <Typography variant="caption" color="text.secondary" component="div">
            {priceLabel}
          </Typography>
          <Typography variant="subtitle1" sx={{ fontWeight: 700, lineHeight: 1.2 }}>
            {priceValue}
          </Typography>
          {salary && (
            <Typography variant="caption" color="text.secondary" component="div">
              {salary}
            </Typography>
          )}
        </Box>
        <Stack direction="row" spacing={1} sx={{ alignItems: 'center', flexShrink: 0, ml: 'auto' }}>
          {actions}
        </Stack>
      </Stack>
    </Paper>
  )
}

// A desktop list's default three columns: the main one (who, and what), a figure (the price) and
// the actions. Every column but the first takes its widest entry, so every row lines up with the
// header; rows are subgrids of the list. A browser without subgrid gets fixed widths instead.
const LIST_COLUMNS = 'minmax(0, 1fr) max-content max-content'
const FALLBACK_COLUMNS = 'minmax(0, 1fr) 160px 240px'
const rowSx = (fallbackColumns: string) =>
  ({
    display: 'grid',
    gridColumn: '1 / -1',
    gridTemplateColumns: 'subgrid',
    alignItems: 'center',
    px: 1.5,
    '@supports not (grid-template-columns: subgrid)': { gridTemplateColumns: fallbackColumns, columnGap: 2 },
  }) as const

/** One row of a desktop RowList: its children are the cells, one per column. */
export function ListRow({ children, testId = 'listing-row' }: { children: ReactNode; testId?: string }) {
  const fallbackColumns = useContext(RowLayoutContext) ?? FALLBACK_COLUMNS
  return (
    <Box data-testid={testId} sx={{ ...rowSx(fallbackColumns), py: 1, borderTop: 1, borderColor: 'divider', '&:hover': { bgcolor: 'action.hover' } }}>
      {children}
    </Box>
  )
}

/** A full-width row of a desktop RowList, heading the rows under it (the player a group of offers is for). */
export function ListGroupRow({ children }: { children: ReactNode }) {
  return (
    <Box
      data-testid="listing-group"
      sx={{ gridColumn: '1 / -1', px: 1.5, py: 0.75, borderTop: 1, borderColor: 'divider', bgcolor: 'action.hover' }}
    >
      {children}
    </Box>
  )
}

/**
 * A market list. On a phone, the children (cards) stacked as always. On desktop (`useIsDesktop`),
 * one outlined grid of compact rows under `header` (one cell per column); the cards inside see
 * `useRowLayout()` and render as a ListRow. `columns` is the grid template, `fallbackColumns` the
 * fixed widths for a browser without subgrid.
 */
export function RowList({
  header,
  columns = LIST_COLUMNS,
  fallbackColumns = FALLBACK_COLUMNS,
  phoneSpacing = 1,
  children,
}: {
  header: ReactNode
  columns?: string
  fallbackColumns?: string
  phoneSpacing?: number
  children: ReactNode
}) {
  const desktop = useIsDesktop()
  if (!desktop) {
    return <Stack spacing={phoneSpacing}>{children}</Stack>
  }
  return (
    <Paper
      variant="outlined"
      sx={{
        display: 'grid',
        gridTemplateColumns: columns,
        columnGap: 2,
        overflow: 'hidden',
        '@supports not (grid-template-columns: subgrid)': { display: 'block' },
      }}
    >
      <Box
        data-testid="listing-header"
        sx={{ ...rowSx(fallbackColumns), py: 0.75, typography: 'caption', fontWeight: 600, color: 'text.secondary' }}
      >
        {header}
      </Box>
      <RowLayoutContext.Provider value={fallbackColumns}>{children}</RowLayoutContext.Provider>
    </Paper>
  )
}

/** A right-aligned header cell (the figures' columns). */
export function HeaderCellEnd({ children }: { children?: ReactNode }) {
  return (
    <Stack direction="row" spacing={1.5} sx={{ alignItems: 'center', justifyContent: 'flex-end' }}>
      {children}
    </Stack>
  )
}

// A listing as one compact desktop row (about a third of the card's height): name, position,
// rating, follow star and the meta line on the first line, the skill strip, specialty and contract
// facts on the second, then the price and the actions in their own columns. The column header
// names the price, so the row leaves out its label.
function ListingRow({ player, formerClub, badge, meta, priceValue, salary, extra, actions }: ListingCardProps) {
  const { t } = useTranslation()
  const theme = useTheme()
  const rating = overallRating(player)
  return (
    <ListRow>
      <Box sx={{ minWidth: 0 }}>
        <Stack direction="row" useFlexGap sx={{ alignItems: 'center', flexWrap: 'wrap', columnGap: 0.75, rowGap: 0.25 }}>
          <CountryFlag code={player.birthCountry} height={14} />
          <Link component={RouterLink} to={`/player/${player.id}`} underline="hover" color="inherit" sx={{ fontWeight: 600, overflowWrap: 'anywhere' }}>
            {player.firstName} {player.lastName}
          </Link>
          <Chip
            size="small"
            variant="outlined"
            translate="no"
            className="notranslate"
            label={t(POSITION_SHORT_LABEL_KEYS[bestCorePosition(player)])}
            sx={{ height: 20 }}
          />
          <Typography variant="subtitle2" sx={{ fontWeight: 700, color: ratingTierColor(rating, theme.palette) }}>
            {rating}
          </Typography>
          {badge}
          {/* One line tall, so the star's touch target overflows it instead of making the line taller. */}
          <Box sx={{ display: 'flex', alignItems: 'center', height: '1.4em' }}>
            <WatchToggle player={player} size="small" />
          </Box>
          {(formerClub || meta) && (
            <Stack direction="row" spacing={0.75} sx={{ alignItems: 'center', flexWrap: 'wrap', rowGap: 0.25, ml: 0.5 }}>
              {formerClub && <MetaItem>{formerClub}</MetaItem>}
              {formerClub && meta && <MetaDot />}
              {meta}
            </Stack>
          )}
        </Stack>
        <Stack direction="row" useFlexGap sx={{ alignItems: 'center', flexWrap: 'wrap', columnGap: 1, rowGap: 0.5, mt: 0.5 }}>
          <SkillChipsRow player={player} inline />
          <SpecialtyChip specialty={player.specialty} dense />
          <ContractMeta player={player} inline />
        </Stack>
      </Box>
      <Box sx={{ textAlign: 'right' }}>
        <Typography variant="subtitle1" component="div" sx={{ fontWeight: 700, lineHeight: 1.2 }}>
          {priceValue}
        </Typography>
        {salary && (
          <Typography variant="caption" color="text.secondary" component="div">
            {salary}
          </Typography>
        )}
        {extra}
      </Box>
      <Stack direction="row" spacing={1} sx={{ alignItems: 'center', justifyContent: 'flex-end' }}>
        {actions}
      </Stack>
    </ListRow>
  )
}

/** Header sort links for one column: clicking the current order flips its direction, any other
 * switches to it. */
export function HeaderSortLabels<T extends string>({ sort, options }: { sort: ListSort<T>; options: SortOption<T>[] }) {
  return (
    <>
      {options.map((option) => {
        const active = sort.value === option.value
        return (
          <TableSortLabel
            key={option.value}
            active={active}
            direction={active ? sort.direction : 'desc'}
            onClick={() => (active ? sort.onToggleDirection() : sort.onChange(option.value))}
            sx={{ fontSize: 'inherit' }}
          >
            {option.label}
          </TableSortLabel>
        )
      })}
    </>
  )
}

/**
 * The players of a market list. On a phone, a stack of ListingCards as always; on desktop
 * (`useIsDesktop`), one outlined list of compact rows under a header that names the columns and,
 * with `sort`, orders the list by clicking a column's figure.
 */
export function ListingList<T extends string>({ priceLabel, sort, children }: { priceLabel: string; sort?: ListSort<T>; children: ReactNode }) {
  const { t } = useTranslation()
  const playerOptions = sort?.options.filter((option) => option.column !== 'price') ?? []
  const priceOptions = sort?.options.filter((option) => option.column === 'price') ?? []
  return (
    <RowList
      header={
        <>
          <Stack direction="row" spacing={1.5} sx={{ alignItems: 'center', flexWrap: 'wrap' }}>
            <span>{t('transfers.table.player')}</span>
            {sort && <HeaderSortLabels sort={sort} options={playerOptions} />}
          </Stack>
          <HeaderCellEnd>
            {sort && priceOptions.length > 0 ? <HeaderSortLabels sort={sort} options={priceOptions} /> : <span>{priceLabel}</span>}
          </HeaderCellEnd>
          <span />
        </>
      }
    >
      {children}
    </RowList>
  )
}

/** A market list's heading. On a phone the title sits above the search bar (`children`), as
 * before; on desktop they share one row, with the number of players the filters let through. */
export function MarketHeading({ title, count, children }: { title?: string; count?: number; children?: ReactNode }) {
  const { t } = useTranslation()
  return (
    <Box sx={{ display: { md: 'flex' }, alignItems: 'center', columnGap: 2 }}>
      {title && (
        <Typography variant="subtitle1" component="h2" sx={{ fontWeight: 600, mb: 1 }}>
          {title}
        </Typography>
      )}
      {count !== undefined && (
        <Typography variant="body2" color="text.secondary" sx={{ display: { xs: 'none', md: 'block' }, mb: 1 }}>
          {t('transfers.filters.resultCount', { count })}
        </Typography>
      )}
      {children}
    </Box>
  )
}

/** The public contract facts of a club's player (openspec/specs/release-clauses "Clause visibility
 * and notifications", pre-contracts "Last-season marker"): his release clause and whether he is in
 * the last season of his contract. Renders nothing for a player with neither. */
export function ContractMeta({ player, inline = false }: { player: Player; inline?: boolean }) {
  const { t } = useTranslation()
  const lastSeason = isLastSeason(player)
  if (player.releaseClause === undefined && !lastSeason) return null
  return (
    <Stack direction="row" spacing={0.75} sx={{ flexWrap: 'wrap', alignItems: 'center', rowGap: 0.25, mt: inline ? 0 : 0.5 }}>
      {player.releaseClause !== undefined && (
        <MetaItem>{t('transfers.releaseClause.meta', { fee: formatCurrency(player.releaseClause) })}</MetaItem>
      )}
      {lastSeason && (
        <Chip size="small" variant="outlined" color="warning" label={t('team.lastSeasonChip')} sx={{ height: 18, fontSize: '0.6875rem' }} />
      )}
    </Stack>
  )
}

/** Search box + "Filters (n)" button: the only filter UI on screen until the sheet is opened. */
export function FilterBar({
  search,
  onSearch,
  activeCount,
  onOpenFilters,
}: {
  search: string
  onSearch: (value: string) => void
  activeCount: number
  onOpenFilters: () => void
}) {
  const { t } = useTranslation()
  return (
    <Stack direction="row" spacing={1} sx={{ alignItems: 'center', mb: 1, width: { md: 440 }, ml: { md: 'auto' } }}>
      <TextField
        label={t('transfers.filters.search')}
        value={search}
        onChange={(event) => onSearch(event.target.value)}
        fullWidth
        type="search"
      />
      <Badge badgeContent={activeCount} color="primary" sx={{ flexShrink: 0 }}>
        <Button variant="outlined" startIcon={<TuneIcon />} onClick={onOpenFilters}>
          {t('transfers.filters.button')}
        </Button>
      </Badge>
    </Stack>
  )
}

export interface ActiveFilter {
  key: string
  label: string
  onDelete: () => void
}

/** The filters currently narrowing the list, as removable chips under the search bar. */
export function ActiveFilterChips({ filters }: { filters: ActiveFilter[] }) {
  if (filters.length === 0) {
    return null
  }
  return (
    <Stack direction="row" spacing={1} sx={{ flexWrap: 'wrap', rowGap: 1, mb: 1.5 }}>
      {filters.map((filter) => (
        <Chip key={filter.key} size="small" label={filter.label} onDelete={filter.onDelete} />
      ))}
    </Stack>
  )
}

/** The sheet holding every filter and the sort order of a market tab: a bottom sheet on a phone, a
 * side sheet from the right edge on desktop (`useIsDesktop`), with the same content and footer. */
export function FilterSheet({
  open,
  onClose,
  resultCount,
  onClear,
  hasActiveFilters,
  children,
}: {
  open: boolean
  onClose: () => void
  resultCount: number
  onClear: () => void
  hasActiveFilters: boolean
  children: ReactNode
}) {
  const { t } = useTranslation()
  const Sheet = useIsDesktop() ? SideSheet : BottomSheet
  return (
    <Sheet
      open={open}
      onClose={onClose}
      title={t('transfers.filters.title')}
      footer={
        <>
          <Button onClick={onClear} disabled={!hasActiveFilters}>
            {t('transfers.filters.clear')}
          </Button>
          <Button variant="contained" onClick={onClose} sx={{ flex: 1 }}>
            {t('transfers.filters.showResults', { count: resultCount })}
          </Button>
        </>
      }
    >
      <Stack spacing={2.5} sx={{ pt: 1 }}>
        {children}
      </Stack>
    </Sheet>
  )
}

/** A min - max pair under one visible group label ("Edad"), each field labelled as well. */
export function RangeFields({
  label,
  min,
  max,
  onMin,
  onMax,
  currency = false,
}: {
  label: string
  min: string
  max: string
  onMin: (value: string) => void
  onMax: (value: string) => void
  currency?: boolean
}) {
  const { t } = useTranslation()
  return (
    <Box component="fieldset" sx={{ border: 0, p: 0, m: 0, minWidth: 0 }}>
      <Typography variant="subtitle2" component="legend" sx={{ mb: 1 }}>
        {label}
      </Typography>
      <Stack direction="row" spacing={1.5}>
        <NumberField label={t('transfers.filters.min')} value={min} onValueChange={onMin} currency={currency} fullWidth />
        <NumberField label={t('transfers.filters.max')} value={max} onValueChange={onMax} currency={currency} fullWidth />
      </Stack>
    </Box>
  )
}

/** Sort field + direction, kept inside the filter sheet instead of a row of its own. */
export function SortControl<T extends string>({
  value,
  onChange,
  direction,
  onToggleDirection,
  options,
}: {
  value: T
  onChange: (value: T) => void
  direction: SortDirection
  onToggleDirection: () => void
  options: SortOption<T>[]
}) {
  const { t } = useTranslation()
  return (
    <Stack direction="row" spacing={1} sx={{ alignItems: 'center' }}>
      <FormControl fullWidth>
        <InputLabel id="sort-field-label">{t('transfers.filters.sortBy')}</InputLabel>
        <Select
          labelId="sort-field-label"
          label={t('transfers.filters.sortBy')}
          value={value}
          onChange={(event: SelectChangeEvent) => onChange(event.target.value as T)}
        >
          {options.map((option) => (
            <MenuItem key={option.value} value={option.value}>
              {option.label}
            </MenuItem>
          ))}
        </Select>
      </FormControl>
      <Tooltip title={t(direction === 'asc' ? 'transfers.filters.sortAscending' : 'transfers.filters.sortDescending')}>
        <IconButton
          onClick={onToggleDirection}
          aria-label={t(direction === 'asc' ? 'transfers.filters.sortAscending' : 'transfers.filters.sortDescending')}
          sx={{ flexShrink: 0, bgcolor: 'action.hover' }}
        >
          {direction === 'asc' ? <ArrowUpwardIcon fontSize="small" /> : <ArrowDownwardIcon fontSize="small" />}
        </IconButton>
      </Tooltip>
    </Stack>
  )
}

// Shared "search by suggested position" filter, reused by every browsable listings tab - filters
// client-side by bestCorePosition since the market listing endpoints don't take a position
// parameter. A toggle group (one tap per position) instead of a dropdown.
export function PositionFilter({ value, onChange }: { value: number | ''; onChange: (value: number | '') => void }) {
  const { t } = useTranslation()
  return (
    <Box component="fieldset" sx={{ border: 0, p: 0, m: 0, minWidth: 0 }}>
      <Typography variant="subtitle2" component="legend" sx={{ mb: 1 }}>
        {t('transfers.filters.position')}
      </Typography>
      <ToggleButtonGroup
        exclusive
        fullWidth
        value={value}
        onChange={(_event, next: number | '' | null) => onChange(next ?? '')}
        aria-label={t('transfers.filters.position')}
      >
        {CORE_POSITIONS.map((position) => (
          <ToggleButton key={position} value={position} translate="no" className="notranslate">
            {t(POSITION_SHORT_LABEL_KEYS[position])}
          </ToggleButton>
        ))}
      </ToggleButtonGroup>
    </Box>
  )
}

// Shared "search by specialty" filter of the transfers, loans and free-agents tabs (openspec
// player-specialties "Market search by specialty"): one toggle chip per specialty, several can be
// on at once and a player passes when his specialty is any of them. Nothing selected is no filter.
export function SpecialtyFilter({ value, onChange }: { value: readonly Specialty[]; onChange: (value: Specialty[]) => void }) {
  const { t } = useTranslation()
  const toggle = (specialty: Specialty) =>
    onChange(value.includes(specialty) ? value.filter((s) => s !== specialty) : [...value, specialty])
  return (
    <Box component="fieldset" sx={{ border: 0, p: 0, m: 0, minWidth: 0 }}>
      <Typography variant="subtitle2" component="legend" sx={{ mb: 1 }}>
        {t('transfers.filters.specialty')}
      </Typography>
      <Stack direction="row" useFlexGap sx={{ flexWrap: 'wrap', gap: 0.75 }}>
        {SPECIALTIES.map((specialty) => {
          const selected = value.includes(specialty)
          return (
            <Chip
              key={specialty}
              label={t(`specialties.${SPECIALTY_KEYS[specialty]}.name`)}
              clickable
              color={selected ? 'primary' : 'default'}
              variant={selected ? 'filled' : 'outlined'}
              onClick={() => toggle(specialty)}
              aria-pressed={selected}
              data-testid={`specialty-filter-${SPECIALTY_KEYS[specialty]}`}
            />
          )
        })}
      </Stack>
    </Box>
  )
}

// Shared "which skill" + "minimum value" pair for the market filters - unlike a rating range
// (which averages the seven skills), this targets one named skill.
export function SkillFilter({
  field,
  onField,
  minValue,
  onMinValue,
}: {
  field: (typeof SKILL_FIELDS)[number]
  onField: (value: (typeof SKILL_FIELDS)[number]) => void
  minValue: string
  onMinValue: (value: string) => void
}) {
  const { t } = useTranslation()
  return (
    <Box component="fieldset" sx={{ border: 0, p: 0, m: 0, minWidth: 0 }}>
      <Typography variant="subtitle2" component="legend" sx={{ mb: 1 }}>
        {t('transfers.filters.skillGroup')}
      </Typography>
      <Stack direction="row" spacing={1.5}>
        <FormControl fullWidth>
          <InputLabel id="skill-field-filter-label">{t('transfers.filters.skill')}</InputLabel>
          <Select
            labelId="skill-field-filter-label"
            label={t('transfers.filters.skill')}
            value={field}
            onChange={(event: SelectChangeEvent) => onField(event.target.value as (typeof SKILL_FIELDS)[number])}
          >
            {SKILL_FIELDS.map((f) => (
              <MenuItem key={f} value={f}>
                {t(SKILL_LABEL_KEYS[f])}
              </MenuItem>
            ))}
          </Select>
        </FormControl>
        <NumberField label={t('transfers.filters.minSkillValue')} value={minValue} onValueChange={onMinValue} max={99} fullWidth />
      </Stack>
    </Box>
  )
}

// Shared "minimum experience" and "minimum leadership" pair of the market filters (openspec
// player-experience / player-leadership "Market search"). Empty is no filter.
export function ExperienceLeadershipFilter({
  minExperience,
  onMinExperience,
  minLeadership,
  onMinLeadership,
}: {
  minExperience: string
  onMinExperience: (value: string) => void
  minLeadership: string
  onMinLeadership: (value: string) => void
}) {
  const { t } = useTranslation()
  return (
    <Stack direction="row" spacing={1.5}>
      <NumberField label={t('transfers.filters.minExperience')} value={minExperience} onValueChange={onMinExperience} max={99} fullWidth />
      <NumberField label={t('transfers.filters.minLeadership')} value={minLeadership} onValueChange={onMinLeadership} max={99} fullWidth />
    </Stack>
  )
}

/** Open/close state for a tab's filter sheet. */
export function useFilterSheet() {
  const [open, setOpen] = useState(false)
  return { open, show: () => setOpen(true), hide: () => setOpen(false) }
}

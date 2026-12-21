import { createContext, useContext, type KeyboardEvent, type ReactNode } from 'react'
import Box from '@mui/material/Box'
import Paper from '@mui/material/Paper'
import Stack from '@mui/material/Stack'
import TableSortLabel from '@mui/material/TableSortLabel'
import { useTheme } from '@mui/material/styles'
import useMediaQuery from '@mui/material/useMediaQuery'
import { Link as RouterLink } from 'react-router-dom'
import { useTranslation } from 'react-i18next'

// Compact desktop lists (the transfer market's tabs, the squad): on a phone a list stays a stack
// of cards; from `md` it is one outlined grid of rows under a header whose labels sort it. A card
// inside a desktop RowList sees useRowLayout() and renders as a ListRow instead.

export type SortDirection = 'asc' | 'desc'

/** One way to order a list. `column` says where its figure shows in the desktop list, so its
 * header can be clicked there: the player column (default) or the price column. */
export interface SortOption<T extends string> {
  value: T
  label: string
  column?: 'player' | 'price'
}

/** A list's current order and how to change it (shared by SortControl and the desktop header). */
export interface ListSort<T extends string> {
  value: T
  onChange: (value: T) => void
  direction: SortDirection
  onToggleDirection: () => void
  options: SortOption<T>[]
}

/** Whether lists are laid out for a wide window (`md` and up). Below that every list keeps its phone
 * layout: one card per item. */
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

/** One row of a desktop RowList: its children are the cells, one per column. With `onClick` the
 * whole row is a button (Enter and Space too) named `ariaLabel`; with `to` it is a link there. */
export function ListRow({
  children,
  testId = 'listing-row',
  onClick,
  ariaLabel,
  to,
}: {
  children: ReactNode
  testId?: string
  onClick?: () => void
  ariaLabel?: string
  to?: string
}) {
  const fallbackColumns = useContext(RowLayoutContext) ?? FALLBACK_COLUMNS
  const interactive = onClick
    ? {
        role: 'button',
        tabIndex: 0,
        'aria-label': ariaLabel,
        onClick,
        onKeyDown: (event: KeyboardEvent) => {
          if (event.target === event.currentTarget && (event.key === 'Enter' || event.key === ' ')) {
            event.preventDefault()
            onClick()
          }
        },
      }
    : {}
  const link = to ? { component: RouterLink, to } : {}
  return (
    <Box
      data-testid={testId}
      {...interactive}
      {...link}
      sx={{
        ...rowSx(fallbackColumns),
        py: 1,
        borderTop: 1,
        borderColor: 'divider',
        '&:hover': { bgcolor: 'action.hover' },
        ...(onClick && { cursor: 'pointer', '&:focus-visible': { outline: 2, outlineColor: 'primary.main', outlineOffset: -2 } }),
        ...(to && { textDecoration: 'none', color: 'inherit' }),
      }}
    >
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
  /** One cell per column; none leaves the list without a header row. */
  header?: ReactNode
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
      {header && (
        <Box
          data-testid="listing-header"
          sx={{ ...rowSx(fallbackColumns), py: 0.75, typography: 'caption', fontWeight: 600, color: 'text.secondary' }}
        >
          {header}
        </Box>
      )}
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

/** The header of a player column whose rows show several facts on one line: its name, then the orders
 * the list can take. "Sort by" sets the links apart from column titles, as they sit over no column. */
export function PlayerHeaderCell<T extends string>({ label, sort, options }: { label: string; sort?: ListSort<T>; options: SortOption<T>[] }) {
  const { t } = useTranslation()
  return (
    <Stack direction="row" spacing={1.5} sx={{ alignItems: 'center', flexWrap: 'wrap' }}>
      <span>{label}</span>
      {sort && options.length > 0 && (
        <>
          <Box component="span" sx={{ fontWeight: 400, pl: 1.5 }}>
            {t('transfers.filters.sortBy')}
          </Box>
          <HeaderSortLabels sort={sort} options={options} />
        </>
      )}
    </Stack>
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


import type { ReactNode } from 'react'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import FormControl from '@mui/material/FormControl'
import InputLabel from '@mui/material/InputLabel'
import MenuItem from '@mui/material/MenuItem'
import Paper from '@mui/material/Paper'
import Select from '@mui/material/Select'
import Stack from '@mui/material/Stack'
import IconButton from '@mui/material/IconButton'
import DeleteOutlinedIcon from '@mui/icons-material/DeleteOutlined'
import { NumberField } from '../../components/NumberField'
import Typography from '@mui/material/Typography'
import { useTranslation } from 'react-i18next'
import { useIsDesktop } from '../../components/RowList'
import { MAX_SCHEDULED_SUBSTITUTIONS, type Player } from '../../api/types'
import type { SubstitutionDraft } from './useSubstitutionDrafts'
import { CountryFlag } from '../../components/CountryFlag'

export interface SubstitutionsEditorProps {
  starters: Player[]
  benchPlayers: Player[]
  unavailability: Map<number, unknown>
  drafts: SubstitutionDraft[]
  usedSubOutIds: Set<number | ''>
  usedSubInIds: Set<number | ''>
  onAdd: () => void
  onRemove: (index: number) => void
  onChange: (index: number, field: keyof SubstitutionDraft, value: number | '') => void
}

// The planned-substitutions section: pick who comes off, who comes on, and at what minute, up to
// MAX_SCHEDULED_SUBSTITUTIONS times. Shared by LineupEditorPage (the team's standing default
// lineup) and MatchLineupForm (a league match's, cup tie's, or friendly's own per-match
// substitutions, see MatchDetailsPage/CupTieDetailsPage/FriendlyMatchPage).
export function SubstitutionsEditor({
  starters,
  benchPlayers,
  unavailability,
  drafts,
  usedSubOutIds,
  usedSubInIds,
  onAdd,
  onRemove,
  onChange,
}: SubstitutionsEditorProps) {
  const { t } = useTranslation()
  // A phone stacks a change's three fields at full width; desktop puts them on one row.
  const desktop = useIsDesktop()
  const FieldsRow = desktop ? DesktopFieldsRow : PhoneFields

  return (
    <Paper variant="outlined" sx={{ p: { xs: 1.5, sm: 2 }, mt: { xs: 2, sm: 3 } }}>
      <Typography variant="subtitle1" gutterBottom>
        {t('lineup.substitutions.title')}
      </Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
        {t('lineup.substitutions.description', { max: MAX_SCHEDULED_SUBSTITUTIONS })}
      </Typography>
      <Stack spacing={1.5}>
        {drafts.map((draft, index) => (
          // One card per change: the three fields stacked at full width (so nothing is left
          // narrow or misaligned) and a 44px delete button.
          <Paper key={index} variant="outlined" sx={{ p: 1.5 }}>
            <Stack direction="row" spacing={1} sx={{ alignItems: 'center', justifyContent: 'space-between', mb: 1.5 }}>
              <Typography variant="subtitle2">{t('lineup.substitutions.changeN', { n: index + 1 })}</Typography>
              <IconButton onClick={() => onRemove(index)} aria-label={t('lineup.substitutions.remove')} edge="end">
                <DeleteOutlinedIcon />
              </IconButton>
            </Stack>
            <FieldsRow>
              <FormControl fullWidth>
                <InputLabel id={`sub-out-label-${index}`}>{t('lineup.substitutions.playerOut')}</InputLabel>
                <Select
                  labelId={`sub-out-label-${index}`}
                  label={t('lineup.substitutions.playerOut')}
                  value={draft.playerOutId}
                  onChange={(e) => onChange(index, 'playerOutId', e.target.value as number)}
                >
                  {starters
                    .filter((p) => p.id === draft.playerOutId || !usedSubOutIds.has(p.id))
                    .map((p) => (
                      <MenuItem key={p.id} value={p.id}>
                        <CountryFlag code={p.birthCountry} height={14} marginRight={0.5} />
                        {p.firstName} {p.lastName}
                      </MenuItem>
                    ))}
                </Select>
              </FormControl>
              <FormControl fullWidth>
                <InputLabel id={`sub-in-label-${index}`}>{t('lineup.substitutions.playerIn')}</InputLabel>
                <Select
                  labelId={`sub-in-label-${index}`}
                  label={t('lineup.substitutions.playerIn')}
                  value={draft.playerInId}
                  onChange={(e) => onChange(index, 'playerInId', e.target.value as number)}
                >
                  {benchPlayers
                    .filter((p) => !unavailability.has(p.id))
                    .filter((p) => p.id === draft.playerInId || !usedSubInIds.has(p.id))
                    .map((p) => (
                      <MenuItem key={p.id} value={p.id}>
                        <CountryFlag code={p.birthCountry} height={14} marginRight={0.5} />
                        {p.firstName} {p.lastName}
                      </MenuItem>
                    ))}
                </Select>
              </FormControl>
              <NumberField
                label={t('lineup.substitutions.minute')}
                value={draft.minute === '' ? '' : String(draft.minute)}
                onValueChange={(digits) => onChange(index, 'minute', digits === '' ? '' : Number(digits))}
                min={1}
                max={90}
                suffix="'"
                fullWidth
              />
            </FieldsRow>
          </Paper>
        ))}
      </Stack>
      <Button
        variant="outlined"
        sx={{ mt: drafts.length > 0 ? 2 : 0 }}
        disabled={drafts.length >= MAX_SCHEDULED_SUBSTITUTIONS}
        onClick={onAdd}
      >
        {t('lineup.substitutions.add')}
      </Button>
    </Paper>
  )
}

function PhoneFields({ children }: { children: ReactNode }) {
  return <Stack spacing={1.5}>{children}</Stack>
}

/** Player out, player in and the minute side by side. */
function DesktopFieldsRow({ children }: { children: ReactNode }) {
  return <Box sx={{ display: 'grid', gridTemplateColumns: 'minmax(0, 1fr) minmax(0, 1fr) 104px', gap: 1.5 }}>{children}</Box>
}

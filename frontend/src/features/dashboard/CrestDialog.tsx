import { useState, type ReactNode } from 'react'
import Alert from '@mui/material/Alert'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import ButtonBase from '@mui/material/ButtonBase'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'
import CheckIcon from '@mui/icons-material/Check'
import { useTranslation } from 'react-i18next'
import { useSetCrest } from '../../api/hooks'
import { useClubCrest } from '../../components/clubCrests'
import { CrestArt } from '../../components/CrestArt'
import { ResponsiveDialog } from '../../components/ResponsiveDialog'
import {
  CREST_COLORS,
  CREST_COLOR_KEYS,
  CREST_PATTERNS,
  CREST_SHAPES,
  crestInk,
  initialsFor,
  type Crest,
  type CrestColor,
} from '../../utils/crest'

const STARTING_CREST: Crest = { shape: 'shield', pattern: 'halves', primary: 'blue', secondary: 'white' }

/** Designs the user's own crest (openspec club-identity "Crest design"): shape, pattern and two
 * colours, with a live preview. Mount it only while open, so it starts from the crest in use. */
export function CrestDialog({ teamId, teamName, onClose }: { teamId: number; teamName: string; onClose: () => void }) {
  const { t } = useTranslation()
  const current = useClubCrest(teamId)
  const [crest, setCrest] = useState<Crest>(current ?? STARTING_CREST)
  const save = useSetCrest()
  const initials = initialsFor(teamName)

  // Choosing the colour the other half already has swaps the two, since they cannot be the same.
  const setColor = (part: 'primary' | 'secondary', color: CrestColor) => {
    const other = part === 'primary' ? 'secondary' : 'primary'
    setCrest((was) => ({ ...was, [part]: color, [other]: was[other] === color ? was[part] : was[other] }))
  }

  return (
    <ResponsiveDialog
      open
      onClose={onClose}
      title={t('dashboard.crest.title')}
      subtitle={teamName}
      maxWidth="sm"
      actions={
        <>
          {current && (
            <Button onClick={() => save.mutate(null, { onSuccess: onClose })} disabled={save.isPending}>
              {t('dashboard.crest.automatic')}
            </Button>
          )}
          <Button variant="contained" onClick={() => save.mutate(crest, { onSuccess: onClose })} disabled={save.isPending}>
            {t('dashboard.crest.save')}
          </Button>
        </>
      }
    >
      <Stack spacing={2}>
        {/* The big crest and the small sizes it is most often seen at. */}
        <Stack direction="row" spacing={2} sx={{ alignItems: 'center', justifyContent: 'center', py: 1 }} aria-hidden>
          {[96, 40, 22].map((size) => (
            <CrestArt key={size} crest={crest} initials={initials} size={size} />
          ))}
        </Stack>
        <Choices label={t('dashboard.crest.shape')}>
          {CREST_SHAPES.map((shape) => (
            <CrestChoice
              key={shape}
              label={t(`dashboard.crest.shapes.${shape}`)}
              crest={{ ...crest, shape }}
              selected={crest.shape === shape}
              onSelect={() => setCrest({ ...crest, shape })}
            />
          ))}
        </Choices>
        <Choices label={t('dashboard.crest.pattern')}>
          {CREST_PATTERNS.map((pattern) => (
            <CrestChoice
              key={pattern}
              label={t(`dashboard.crest.patterns.${pattern}`)}
              crest={{ ...crest, pattern }}
              selected={crest.pattern === pattern}
              onSelect={() => setCrest({ ...crest, pattern })}
            />
          ))}
        </Choices>
        {(['primary', 'secondary'] as const).map((part) => (
          <Choices key={part} label={t(`dashboard.crest.${part}`)}>
            {CREST_COLOR_KEYS.map((color) => (
              <ColorChoice
                key={color}
                label={t(`dashboard.crest.colors.${color}`)}
                color={color}
                selected={crest[part] === color}
                onSelect={() => setColor(part, color)}
              />
            ))}
          </Choices>
        ))}
        {save.isError && <Alert severity="error">{t('dashboard.crest.error')}</Alert>}
      </Stack>
    </ResponsiveDialog>
  )
}

function Choices({ label, children }: { label: string; children: ReactNode }) {
  return (
    <Box role="group" aria-label={label}>
      <Typography variant="subtitle2" sx={{ mb: 0.5 }}>
        {label}
      </Typography>
      <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 0.5 }}>{children}</Box>
    </Box>
  )
}

function CrestChoice({ label, crest, selected, onSelect }: { label: string; crest: Crest; selected: boolean; onSelect: () => void }) {
  return (
    <ButtonBase
      onClick={onSelect}
      aria-label={label}
      aria-pressed={selected}
      title={label}
      sx={{ width: 56, height: 56, borderRadius: 2, border: 2, borderColor: selected ? 'primary.main' : 'transparent', bgcolor: selected ? 'action.selected' : undefined }}
    >
      <CrestArt crest={crest} initials="" size={36} />
    </ButtonBase>
  )
}

function ColorChoice({ label, color, selected, onSelect }: { label: string; color: CrestColor; selected: boolean; onSelect: () => void }) {
  return (
    <ButtonBase onClick={onSelect} aria-label={label} aria-pressed={selected} title={label} sx={{ width: 44, height: 44, borderRadius: '50%' }}>
      <Box
        sx={{
          width: 34,
          height: 34,
          borderRadius: '50%',
          bgcolor: CREST_COLORS[color],
          color: crestInk(color),
          border: 1,
          borderColor: 'divider',
          outline: selected ? '2px solid' : 'none',
          outlineColor: (theme) => theme.palette.primary.main,
          outlineOffset: 2,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        {selected && <CheckIcon fontSize="small" />}
      </Box>
    </ButtonBase>
  )
}

import Box from '@mui/material/Box'
import Stack from '@mui/material/Stack'
import { useTranslation } from 'react-i18next'

/** A team's latest league results ("W" / "D" / "L", oldest first, the latest on the right) as a
 * strip of small coloured squares. Each square carries the letter as well as the colour, so the
 * result never depends on telling green from red. */
export function FormDots({ form }: { form: readonly string[] | undefined }) {
  const { t } = useTranslation()
  if (!form || form.length === 0) {
    return null
  }
  const label = form.map((result) => t(`common.resultLong.${keyOf(result)}`)).join(', ')

  return (
    <Stack direction="row" spacing={0.25} role="img" aria-label={label} sx={{ justifyContent: 'center' }}>
      {form.map((result, index) => {
        const key = keyOf(result)
        return (
          <Box
            key={index}
            aria-hidden="true"
            sx={{
              width: 18,
              height: 18,
              borderRadius: 0.5,
              display: 'grid',
              placeItems: 'center',
              typography: 'chipLabel',
              fontWeight: 700,
              lineHeight: 1,
              color: key === 'draw' ? 'text.primary' : '#fff',
              bgcolor: key === 'win' ? 'success.main' : key === 'loss' ? 'error.main' : 'action.disabledBackground',
            }}
          >
            {t(`common.result.${key}`)}
          </Box>
        )
      })}
    </Stack>
  )
}

function keyOf(result: string): 'win' | 'draw' | 'loss' {
  return result === 'W' ? 'win' : result === 'L' ? 'loss' : 'draw'
}

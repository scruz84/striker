import Box from '@mui/material/Box'
import { forwardRef, type ReactNode } from 'react'
import { PITCH_HEIGHT, PITCH_HEIGHT_HALF, PITCH_WIDTH_LANDSCAPE, PITCH_WIDTH, PITCH_HEIGHT_LANDSCAPE } from './pitchLayout'

/** The striped-grass backdrop and line markings shared by every pitch view in the app. Children
 * are absolutely positioned slot contents laid out in the same coordinate space as
 * pitchLayout.layoutPitchSlots - pass the same `half`/`height` to both. `half` shows only the
 * occupied own-half-plus-halfway-line (PITCH_HEIGHT_HALF tall) instead of the full pitch - see
 * PITCH_HEIGHT_HALF's comment in pitchLayout.ts. Pass `height` to override the canvas height
 * used for both the aspect ratio and the markings (still drawn in full - both goal boxes, center
 * circle - just scaled to that height) - see PITCH_HEIGHT_HEAD_TO_HEAD's own two-teams-on-one-
 * pitch view, which needs a taller canvas than the single-team default. */
export function PitchField({
  children,
  half = false,
  height: heightOverride,
  maxWidth = 420,
  orientation = 'portrait',
}: {
  children: ReactNode
  half?: boolean
  height?: number
  /** Cap on the pitch's width (the default suits a phone-sized diagram); responsive values work. */
  maxWidth?: number | Record<string, number>
  /** `landscape` lays the pitch on its side (goals left and right) on its own PITCH_WIDTH_LANDSCAPE x
   * PITCH_HEIGHT_LANDSCAPE canvas - used by the head-to-head view on wide screens; `half`/`height` do not apply. */
  orientation?: 'portrait' | 'landscape'
}) {
  const landscape = orientation === 'landscape'
  const width = landscape ? PITCH_WIDTH_LANDSCAPE : PITCH_WIDTH
  const height = landscape ? PITCH_HEIGHT_LANDSCAPE : (heightOverride ?? (half ? PITCH_HEIGHT_HALF : PITCH_HEIGHT))
  return (
    <Box
      sx={{
        position: 'relative',
        width: '100%',
        // Without a cap, a wide layout column (e.g. the lineup editor's 8/12 grid span) blows
        // this up far larger than a formation diagram needs to be.
        maxWidth,
        mx: 'auto',
        aspectRatio: `${width} / ${height}`,
        // The slots' name labels size themselves in cqw, a share of this width (see pitchLayout.labelMaxWidth).
        containerType: 'inline-size',
      }}
    >
      {/* Grass + markings live in their own clipped layer so the rounded corners stay clean.
          Slot contents (below) are siblings, NOT children of this layer - a row placed close to
          an edge (the goalkeeper's, hugging the goal line) can then render its full clickable
          chip even if that chip's box slightly overhangs the pitch's visual bounds, instead of
          having the overhanging part silently clipped away and left unclickable. */}
      <Box
        sx={{
          position: 'absolute',
          inset: 0,
          borderRadius: 2,
          overflow: 'hidden',
          background: `repeating-linear-gradient(${landscape ? 90 : 180}deg, #3f8f46 0px, #3f8f46 40px, #388240 40px, #388240 80px)`,
        }}
      >
        {landscape ? <LandscapeMarkings /> : <PitchMarkings half={half} height={height} />}
      </Box>
      {children}
    </Box>
  )
}

// Both goal boxes, the halfway line and the center circle of the landscape canvas (home's goal on the left).
function LandscapeMarkings() {
  const line = 'rgba(255,255,255,0.7)'
  const w = PITCH_WIDTH_LANDSCAPE
  const h = PITCH_HEIGHT_LANDSCAPE
  return (
    <svg
      viewBox={`0 0 ${w} ${h}`}
      preserveAspectRatio="none"
      style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', pointerEvents: 'none' }}
    >
      <rect x={4} y={4} width={w - 8} height={h - 8} fill="none" stroke={line} strokeWidth={2} />
      <line x1={w / 2} y1={4} x2={w / 2} y2={h - 4} stroke={line} strokeWidth={2} />
      <circle cx={w / 2} cy={h / 2} r={46} fill="none" stroke={line} strokeWidth={2} />
      <circle cx={w / 2} cy={h / 2} r={2.5} fill={line} />
      {[4, w - 4].map((goalLineX) => {
        const dir = goalLineX < w / 2 ? 1 : -1
        const box = (depth: number, span: number) => (
          <rect x={dir > 0 ? goalLineX : goalLineX - depth} y={(h - span) / 2} width={depth} height={span} fill="none" stroke={line} strokeWidth={2} />
        )
        return (
          <g key={goalLineX}>
            {box(86, 190)}
            {box(30, 84)}
          </g>
        )
      })}
    </svg>
  )
}

function PitchMarkings({ half, height }: { half: boolean; height: number }) {
  const line = 'rgba(255,255,255,0.7)'
  const centerX = PITCH_WIDTH / 2

  return (
    <svg
      viewBox={`0 0 ${PITCH_WIDTH} ${height}`}
      preserveAspectRatio="none"
      style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', pointerEvents: 'none' }}
    >
      <rect x={4} y={4} width={PITCH_WIDTH - 8} height={height - 8} fill="none" stroke={line} strokeWidth={2} />
      {/* own penalty + goal area, near the goalkeeper */}
      <rect x={70} y={height - 90} width={160} height={86} fill="none" stroke={line} strokeWidth={2} />
      <rect x={112} y={height - 34} width={76} height={30} fill="none" stroke={line} strokeWidth={2} />
      {half ? (
        // Halfway line along the top edge, with the center circle cut off by it (only the arc
        // bulging into the visible half is drawn) - the standard "half pitch" broadcast graphic.
        <path
          d={`M ${centerX - 42} 4 A 42 42 0 0 0 ${centerX + 42} 4`}
          fill="none"
          stroke={line}
          strokeWidth={2}
        />
      ) : (
        <>
          <line x1={4} y1={height / 2} x2={PITCH_WIDTH - 4} y2={height / 2} stroke={line} strokeWidth={2} />
          <circle cx={centerX} cy={height / 2} r={42} fill="none" stroke={line} strokeWidth={2} />
          <circle cx={centerX} cy={height / 2} r={2.5} fill={line} />
          {/* opponent penalty + goal area, near the strikers */}
          <rect x={70} y={4} width={160} height={86} fill="none" stroke={line} strokeWidth={2} />
          <rect x={112} y={4} width={76} height={30} fill="none" stroke={line} strokeWidth={2} />
        </>
      )}
    </svg>
  )
}

/** Positions a child (a player chip, a placeholder) at a pitchLayout slot coordinate. Forwards
 * its ref to the positioned element itself - a droppable slot needs its hit-area ref on exactly
 * this element, not a wrapper around it. Pass the same `pitchHeight` (and, on the landscape canvas, `pitchWidth`) the slot's coordinates were computed
 * against (PITCH_HEIGHT_HALF for a `half` PitchField, PITCH_HEIGHT otherwise). */
export const PitchSlotPosition = forwardRef<
  HTMLDivElement,
  { x: number; y: number; pitchHeight?: number; pitchWidth?: number; children: ReactNode }
>(function PitchSlotPosition({ x, y, pitchHeight = PITCH_HEIGHT, pitchWidth = PITCH_WIDTH, children }, ref) {
  return (
    <Box
      ref={ref}
      sx={{
        position: 'absolute',
        left: `${(x / pitchWidth) * 100}%`,
        top: `${(y / pitchHeight) * 100}%`,
        transform: 'translate(-50%, -22px)',
      }}
    >
      {children}
    </Box>
  )
})

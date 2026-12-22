import { useId } from 'react'
import { CREST_COLORS, crestInk, type Crest, type CrestPattern, type CrestShape } from '../utils/crest'

// Every crest is drawn in a 40 x 40 box.
const OUTLINES: Record<CrestShape, string> = {
  shield: 'M8 2H32Q38 2 38 8V20C38 31 30 38 20 38S2 31 2 20V8Q2 2 8 2Z',
  pointed: 'M3 2.5H37V19C37 28 30 34 20 38.5C10 34 3 28 3 19Z',
  round: 'M20 2A18 18 0 0 1 20 38A18 18 0 0 1 20 2Z',
  hexagon: 'M20 1.5L36.5 10.5V29.5L20 38.5L3.5 29.5V10.5Z',
  square: 'M8 2.5H32Q37.5 2.5 37.5 8V32Q37.5 37.5 32 37.5H8Q2.5 37.5 2.5 32V8Q2.5 2.5 8 2.5Z',
}

const PATTERNS: Record<CrestPattern, string | null> = {
  plain: null,
  halves: 'M20 0H40V40H20Z',
  stripes: 'M8 0H16V40H8ZM24 0H32V40H24Z',
  hoops: 'M0 8H40V16H0ZM0 24H40V32H0Z',
  sash: 'M0 0H10L40 30V40H30L0 10Z',
}

/** An owner-designed crest: its shape in the main colour, the pattern and the edge in the second one,
 * and the club's initials, outlined with the main colour so they read over any pattern. */
export function CrestArt({ crest, initials, size }: { crest: Crest; initials: string; size: number }) {
  const clipId = `crest-${useId().replace(/\W/g, '')}`
  const primary = CREST_COLORS[crest.primary]
  const secondary = CREST_COLORS[crest.secondary]
  const outline = OUTLINES[crest.shape]
  const pattern = PATTERNS[crest.pattern]
  // Never below 11px on screen, the app's minimum readable size (#272), however small the badge.
  const fontSize = Math.max((11 / size) * 40, 15)

  return (
    <svg width={size} height={size} viewBox="0 0 40 40" style={{ display: 'block', flexShrink: 0, overflow: 'visible' }}>
      <clipPath id={clipId}>
        <path d={outline} />
      </clipPath>
      {/* A thin line in the text colour, so a white or a black crest still ends somewhere. */}
      <path d={outline} fill="none" stroke="currentColor" strokeOpacity={0.35} strokeWidth={3.5} />
      <path d={outline} fill={primary} />
      {pattern && <path d={pattern} fill={secondary} clipPath={`url(#${clipId})`} />}
      <path d={outline} fill="none" stroke={secondary} strokeWidth={2} />
      <text
        x={20}
        y={crest.shape === 'pointed' ? 18 : 20}
        dominantBaseline="central"
        textAnchor="middle"
        fontSize={fontSize}
        fontWeight={700}
        fill={crestInk(crest.primary)}
        stroke={pattern ? primary : 'none'}
        strokeWidth={fontSize / 4}
        strokeLinejoin="round"
        style={{ paintOrder: 'stroke' }}
      >
        {initials}
      </text>
    </svg>
  )
}

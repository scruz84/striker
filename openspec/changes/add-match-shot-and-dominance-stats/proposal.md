# Proposal

## Why

The match summary only shows chances, cards and injuries. A manager who loses 0-1 cannot see whether
the attack was unlucky, wasteful or never in the game. The simulation already knows both answers: who
won the midfield each minute, and (with one more draw) how each miss ended.

## What Changes

- Every missed chance records how it ended: saved, off the woodwork or off target. It is drawn after
  the chance is already missed, so scores and chance counts do not change.
- The summary adds **midfield dominance** (share of the central midfield strength over the match) and
  **shots on target** (goals plus saves).
- The chronicle narrates a miss with lines that fit how it ended, so a shot counted as saved never
  reads "off target".
- The Help page explains what each figure means.

## Decisions

- Dominance is the central midfield share, not a made-up possession figure: it is what the engine
  uses to pick the side of each chance.
- A shot off the woodwork is not on target, as in real statistics.
- Matches played before this change have no outcomes, so they show no shots on target instead of a
  wrong number. Their dominance does show while their minutes are kept.
- Shares of misses: open play 45% saved, 7% woodwork; penalties 75% and 10%; direct free kicks 40%
  and 8%; the rest off target.

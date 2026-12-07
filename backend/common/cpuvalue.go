package common

import "math"

// What a CPU team makes of a player's experience and specialty (openspec/specs/cpu-team-management
// "Abilities in CPU decisions"). A CPU judges a player by the value he will have in a match, not by
// the raw skills on his card: his experience lifts every skill, an Enforcer or a Playmaker reshapes
// some of them, and an attacking specialty makes his shots better. All of it is read through
// CpuSlotValue, which every CPU lineup, substitution, market and roster decision uses instead of
// PositionValue (human-facing screens and the match-day backfill keep the raw skills).

// ScaleSkill multiplies a skill by factor, rounded and kept within 0-99. The match engine and the
// CPU's valuation use this one function, so a CPU sees the skill a match will use.
func ScaleSkill(value int, factor float64) int {
	scaled := int(math.Round(float64(value) * factor))
	if scaled < 0 {
		return 0
	}
	if scaled > 99 {
		return 99
	}
	return scaled
}

// ApplySpecialtySkills applies the effects of a specialty that reshape a player's effective skills
// (openspec player-specialties "Enforcer and Playmaker"): an Enforcer's Defense and Midfield x1.06, and
// a Playmaker's Pass and Midfield x(1 + 0.08 x the side's mentality factor) with his Defense x0.8.
func ApplySpecialtySkills(p *Player, mentality int) {
	switch p.Specialty {
	case SpecialtyEnforcer:
		p.Defense = ScaleSkill(p.Defense, EnforcerSkillMultiplier)
		p.Midfield = ScaleSkill(p.Midfield, EnforcerSkillMultiplier)
	case SpecialtyPlaymaker:
		bonus := 1 + PlaymakerBonus*PlaymakerMentalityFactor(mentality)
		p.Pass = ScaleSkill(p.Pass, bonus)
		p.Midfield = ScaleSkill(p.Midfield, bonus)
		p.Defense = ScaleSkill(p.Defense, PlaymakerDefenseFactor)
	}
}

// EffectivePlayer is p as a match sees him before the first minute: every skill raised by his
// experience and then reshaped by his specialty, in one rounding as the match does (a player without
// experience or a specialty is returned as he is). The CPU values lineups at balanced mentality, which
// it only decides at kickoff.
func EffectivePlayer(p Player, mentality int) Player {
	if factor := ExperienceBonusFactor(p.Experience); factor != 1 {
		p.GoalKeeper = ScaleSkill(p.GoalKeeper, factor)
		p.Defense = ScaleSkill(p.Defense, factor)
		p.Lateral = ScaleSkill(p.Lateral, factor)
		p.Pass = ScaleSkill(p.Pass, factor)
		p.Midfield = ScaleSkill(p.Midfield, factor)
		p.Dribbling = ScaleSkill(p.Dribbling, factor)
		p.Shot = ScaleSkill(p.Shot, factor)
	}
	ApplySpecialtySkills(&p, mentality)
	return p
}

// Slot-value points of an attacking specialty for a player at the slot of the striker line (the line
// that takes 70% of the open-play shots, two players in a 4-4-2), worth the same as that many points of
// a striker's slot value in the expected-goals projection (engine TestSpecialtyPointsMatchProjection
// checks them against it). Other slots get a share of it by how often their line shoots
// (shooterLineShare). An Aerial's flank bonus and central penalty depend on the chance, not on the slot,
// so they net to one point wherever he shoots from.
const (
	AerialPoints    = 1.0
	DribblerPoints  = 7.0
	SpeedsterPoints = 3.5
	MaverickPoints  = 4.5
	// SetPiecePoints is a set-piece specialist's worth in any outfield slot, as the penalties and
	// free kicks he takes come to him wherever he plays: about 6.3 chances a match per side, 2.2%
	// penalties at +5 points of conversion and 6.5% free kicks at +4 come to 0.023 goals a match, about
	// four points of a striker's slot value (one point is worth about 0.005 goals of goal difference).
	SetPiecePoints = 4.0
)

// shooterLineShare is how much of a striker-line player's shooting a slot gets: the strikers' line
// takes 70% of the shots, the midfield 20% and the defence 10%, each spread over its line - read here
// for the 4-4-2 the CPU's valuations assume, as a share of what a striker slot gets.
func shooterLineShare(position int) float64 {
	switch position {
	case STRIKER, LATERAL_STRIKER_LEFT, LATERAL_STRIKER_RIGHT:
		return 1
	case MIDFIELD, LATERAL_MIDFIELD_LEFT, LATERAL_MIDFIELD_RIGHT:
		return 0.3
	case DEFENSE, LATERAL_DEFENSE_LEFT, LATERAL_DEFENSE_RIGHT:
		return 0.15
	}
	return 0
}

// SpecialtyAttackPoints is what a specialty adds to a player's value at position through his shots (0
// for a specialty that works through skills or fatigue, and for a goalkeeper).
func SpecialtyAttackPoints(s Specialty, position int) float64 {
	share := shooterLineShare(position)
	switch s {
	case SpecialtyAerial:
		return AerialPoints * share
	case SpecialtyDribbler:
		return DribblerPoints * share
	case SpecialtySpeedster:
		return SpeedsterPoints * share
	case SpecialtyMaverick:
		return MaverickPoints * share
	case SpecialtySetPiece:
		if position == GOALKEEPER {
			return 0
		}
		return SetPiecePoints
	}
	return 0
}

// specialtyFatigueGain is the share of his value a player's specialty saves (or, below 0, costs) him
// over a whole match through his fatigue: an Ironman tires at 0.6 of the usual rate and a Speedster at
// 1.25, so against a player of the same Stamina the average factor over 90 minutes moves by
// (1 - factor) x FatigueMaxPenalty x (99 - Stamina) / 99 / 2.
func specialtyFatigueGain(p Player) float64 {
	return (1 - SpecialtyFatigueFactor(p.Specialty)) * FatigueMaxPenalty * float64(99-p.Stamina) / 99 / 2
}

// CpuFreshValue is p's value at position as a fresh match sees him: PositionValue of his effective skills
// plus what his specialty adds through his shots, without any fatigue (a planned substitution models
// fatigue itself, see aiSubstitutionGain).
func CpuFreshValue(position int, p Player) int {
	value := float64(PositionValue(position, EffectivePlayer(p, MENTALITY_BALANCED)))
	value += SpecialtyAttackPoints(p.Specialty, position)
	return int(math.Round(value))
}

// CpuSlotValue is p's value at position over a whole match - CpuFreshValue with his specialty's effect on
// his fatigue (an Ironman keeps more of his value, a Speedster loses more) - which is what a CPU picks
// its XI by, judges a squad's strength by and weighs a signing or a sale by. A player without experience
// or a specialty is worth exactly PositionValue.
func CpuSlotValue(position int, p Player) int {
	value := float64(PositionValue(position, EffectivePlayer(p, MENTALITY_BALANCED)))
	value *= 1 + specialtyFatigueGain(p)
	value += SpecialtyAttackPoints(p.Specialty, position)
	return int(math.Round(value))
}

package common

import "math/rand"

// Specialty is a player's one permanent speciality, or none (openspec/specs/player-specialties).
// It is rolled once when the player is created (RollSpecialty) and never changes afterwards. The
// numbers are stored in players.specialty and sent to the client as they are.
type Specialty int

const (
	// SpecialtyUnrolled is stored only for a player that existed before the specialties shipped and
	// that engine.BackfillPlayerSpecialties has not reached yet. It never leaves the database: the
	// scans map it to SpecialtyNone (Player.normalizeSpecialty).
	SpecialtyUnrolled Specialty = -1
	SpecialtyNone     Specialty = 0
	// SpecialtyAerial finishes crosses; a central Aerial defender halves the bonus.
	SpecialtyAerial Specialty = 1
	// SpecialtyDribbler gets more clear-cut chances; a central Speedster defender halves it.
	SpecialtyDribbler Specialty = 2
	// SpecialtySpeedster runs in behind the defence, tires faster and, as a defender, catches
	// Dribblers and Speedsters.
	SpecialtySpeedster Specialty = 3
	// SpecialtyEnforcer is stronger in Defense and Midfield and picks up more cards.
	SpecialtyEnforcer Specialty = 4
	// SpecialtyMaverick makes his shots more extreme: more clear-cut and more half-chances.
	SpecialtyMaverick Specialty = 5
	// SpecialtyPlaymaker drives the midfield, most of all in an attacking side, at some cost in Defense.
	SpecialtyPlaymaker Specialty = 6
	// SpecialtyIronman is rarely injured, back sooner and tires less.
	SpecialtyIronman Specialty = 7
	// SpecialtySetPiece is deadly from penalties and direct free kicks.
	SpecialtySetPiece Specialty = 8
)

// specialtyKeys are the locale keys of each specialty (frontend `specialties.<key>`).
var specialtyKeys = map[Specialty]string{
	SpecialtyAerial:    "aerial",
	SpecialtyDribbler:  "dribbler",
	SpecialtySpeedster: "speedster",
	SpecialtyEnforcer:  "enforcer",
	SpecialtyMaverick:  "maverick",
	SpecialtyPlaymaker: "playmaker",
	SpecialtyIronman:   "ironman",
	SpecialtySetPiece:  "setPiece",
}

// Key is the specialty's locale key, or "" for none.
func (s Specialty) Key() string { return specialtyKeys[s] }

// Valid reports whether s is none or one of the eight specialties.
func (s Specialty) Valid() bool { return s >= SpecialtyNone && s <= SpecialtySetPiece }

// SpecialtyShare is the share of players, goalkeepers apart, that get a specialty.
const SpecialtyShare = 0.30

// Effect constants (openspec player-specialties). They are starting values: the calibration test
// (engine TestSpecialtyCalibration) keeps goals per match within 0.05 of a league without them.
const (
	// Aerial: attack value factor on a flank chance he shoots (vs an Aerial central defender on the
	// pitch) and on a central one.
	AerialFlankMultiplier         = 1.08
	AerialFlankMultiplierVsAerial = 1.04
	AerialCentralMultiplier       = 0.95

	// Dribbler: points added to the clear-cut probability of a chance he shoots (halved vs a
	// Speedster central defender on the pitch).
	DribblerClearCutBonus            = 0.10
	DribblerClearCutBonusVsSpeedster = 0.05

	// Speedster: probability that a chance he shoots is a breakaway (halved vs a Speedster central
	// defender or full-back on the pitch), the share of the defending line that still counts in a
	// breakaway, and his fatigue factor.
	SpeedsterBreakawayProb            = 0.10
	SpeedsterBreakawayProbVsSpeedster = 0.05
	SpeedsterBreakawayLineFactor      = 0.4
	SpeedsterFatigueFactor            = 1.25

	// Enforcer: factor on his effective Defense and Midfield, and his weight in the card draw.
	EnforcerSkillMultiplier = 1.06
	EnforcerCardWeight      = 1.6

	// Maverick: probabilities that one of his open-play shots is forced clear-cut or half-chance.
	MaverickClearCutProb   = 0.10
	MaverickHalfChanceProb = 0.10

	// Playmaker: bonus on effective Pass and Midfield (times the mentality factor) and the factor on Defense.
	PlaymakerBonus         = 0.08
	PlaymakerDefenseFactor = 0.8

	// Ironman: weight in the injury draw, matches taken off an injury and fatigue factor.
	IronmanInjuryWeight    = 0.3
	IronmanInjuryReduction = 1
	IronmanFatigueFactor   = 0.6

	// Set-piece specialist: probability added to a penalty and to a direct free kick he takes, and
	// the points added to his score when the automatic rule picks the taker.
	SetPiecePenaltyBonus   = 0.05
	SetPieceFreeKickBonus  = 0.04
	SetPieceTakerPickBonus = 10.0
)

// PlaymakerMentalityFactor scales the Playmaker's bonus: 1.25 for an Attacking side, 1 Balanced,
// 0.5 Defensive.
func PlaymakerMentalityFactor(mentality int) float64 {
	switch mentality {
	case MENTALITY_ATTACKING:
		return 1.25
	case MENTALITY_DEFENSIVE:
		return 0.5
	}
	return 1
}

// SpecialtyFatigueFactor multiplies the maximum fatigue penalty of a player: a Speedster tires
// faster, an Ironman slower.
func SpecialtyFatigueFactor(s Specialty) float64 {
	switch s {
	case SpecialtySpeedster:
		return SpeedsterFatigueFactor
	case SpecialtyIronman:
		return IronmanFatigueFactor
	}
	return 1
}

// FatigueMultiplierForPlayer is FatigueMultiplierWithPenalty for p, whose specialty scales the
// side's maximum penalty. The engine and the CPU lineup planner both use it, so the planner's
// substitutions read the fatigue the match will apply.
func FatigueMultiplierForPlayer(p Player, minutesPlayed float64, maxPenalty float64) float64 {
	return FatigueMultiplierWithPenalty(p.Stamina, minutesPlayed, maxPenalty*SpecialtyFatigueFactor(p.Specialty))
}

// Slot families a specialty is weighted by: the slot a player is best at.
const (
	familyCentralDefender = iota
	familyFullBack
	familyCentralMidfielder
	familyWideMidfielder
	familyStriker
	familyWideStriker
	familyCount
)

// specialtySlots are the outfield slots a player's best slot is chosen among, one per family above
// in the same order, which is also the tie-break order. The right-hand slots have the left-hand weights.
var specialtySlots = []int{
	DEFENSE, LATERAL_DEFENSE_LEFT, MIDFIELD, LATERAL_MIDFIELD_LEFT, STRIKER, LATERAL_STRIKER_LEFT,
}

// KeeperProfileMargin is how far his GoalKeeper value must exceed his best outfield slot value for
// a player to count as a goalkeeper, who never gets a specialty. A plain "best slot is the goalkeeper"
// would exclude a third of all players: the goalkeeper slot is one raw skill, which varies more
// than any blended outfield slot, so it is the highest one for most players by chance alone.
const KeeperProfileMargin = 10

// specialtyWeights are the roll weights of each specialty for a player whose best slot is each
// family (columns: central defender, full-back, central midfielder, wide midfielder, striker,
// wide striker). SpecialtyAerial is row 0, and so on in constant order.
var specialtyWeights = [8][familyCount]int{
	{3, 1, 1, 0, 3, 1}, // Aerial
	{0, 1, 3, 2, 2, 3}, // Dribbler
	{1, 3, 0, 3, 2, 3}, // Speedster
	{3, 3, 3, 1, 1, 0}, // Enforcer
	{0, 0, 2, 2, 3, 3}, // Maverick
	{0, 0, 4, 1, 0, 0}, // Playmaker
	{1, 1, 1, 1, 1, 1}, // Ironman
	{0, 1, 2, 2, 2, 1}, // Set-piece specialist
}

// SpecialtyRand is the randomness RollSpecialty needs; *rand.Rand satisfies it, and
// GlobalSpecialtyRand wraps the package-level generator the player generators already use.
type SpecialtyRand interface {
	Float64() float64
	Intn(n int) int
}

type globalSpecialtyRand struct{}

func (globalSpecialtyRand) Float64() float64 { return rand.Float64() }
func (globalSpecialtyRand) Intn(n int) int   { return rand.Intn(n) }

// GlobalSpecialtyRand draws from math/rand's shared generator.
var GlobalSpecialtyRand SpecialtyRand = globalSpecialtyRand{}

// bestSpecialtyFamily returns the slot family p is best at, and false when p has a goalkeeper
// profile (see KeeperProfileMargin). Ties go to the earlier family.
func bestSpecialtyFamily(p Player) (int, bool) {
	bestFamily := 0
	bestValue := PositionValue(specialtySlots[0], p)
	for i := 1; i < len(specialtySlots); i++ {
		if v := PositionValue(specialtySlots[i], p); v > bestValue {
			bestFamily, bestValue = i, v
		}
	}
	if PositionValue(GOALKEEPER, p)-bestValue >= KeeperProfileMargin {
		return 0, false
	}
	return bestFamily, true
}

// RollSpecialty draws p's specialty: none for a player with a goalkeeper profile, otherwise
// SpecialtyShare of players get one, picked by the weights of their best slot's family.
func RollSpecialty(r SpecialtyRand, p Player) Specialty {
	family, outfield := bestSpecialtyFamily(p)
	if !outfield {
		return SpecialtyNone
	}
	if r.Float64() >= SpecialtyShare {
		return SpecialtyNone
	}
	total := 0
	for _, weights := range specialtyWeights {
		total += weights[family]
	}
	pick := r.Intn(total)
	for i, weights := range specialtyWeights {
		pick -= weights[family]
		if pick < 0 {
			return Specialty(i + 1)
		}
	}
	return SpecialtyNone
}

// rollSpecialtyForSkills rolls the specialty of a player about to be inserted, from his seven
// skills, with the shared generator the player generators already use.
func rollSpecialtyForSkills(goalKeeper, defense, lateral, pass, midfield, dribbling, shot int) Specialty {
	return RollSpecialty(GlobalSpecialtyRand, Player{
		GoalKeeper: goalKeeper, Defense: defense, Lateral: lateral, Pass: pass,
		Midfield: midfield, Dribbling: dribbling, Shot: shot,
	})
}

// SpecialtyBackfillBatchSize is how many unrolled players one BackfillPlayerSpecialtiesBatch rolls.
const SpecialtyBackfillBatchSize = 500

// GetUnrolledPlayersForUpdateStmtSql locks a batch of players still marked unrolled; a replica that
// meets rows another one holds skips them, so no player is rolled twice.
const GetUnrolledPlayersForUpdateStmtSql = "SELECT player_id, goal_keeper, defense, \"lateral\", pass, midfield, dribbling, shot " +
	"FROM players WHERE specialty = -1 ORDER BY player_id LIMIT $1 FOR UPDATE SKIP LOCKED"

const SetRolledSpecialtyStmtSql = "UPDATE players SET specialty = $1 WHERE player_id = $2 AND specialty = -1"

// BackfillPlayerSpecialtiesBatch rolls up to limit players that existed before specialties shipped
// (specialty -1), in one transaction, and returns how many it rolled. It returns 0 once none are
// left, or when every remaining one is locked by another replica's batch.
func BackfillPlayerSpecialtiesBatch(dbCtx *DatabaseContext, r SpecialtyRand, limit int) (int, error) {
	tx, err := dbCtx.Db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	rows, err := tx.Query(GetUnrolledPlayersForUpdateStmtSql, limit)
	if err != nil {
		return 0, err
	}
	type unrolled struct {
		id int64
		p  Player
	}
	var batch []unrolled
	for rows.Next() {
		var u unrolled
		if err := rows.Scan(&u.id, &u.p.GoalKeeper, &u.p.Defense, &u.p.Lateral, &u.p.Pass, &u.p.Midfield, &u.p.Dribbling, &u.p.Shot); err != nil {
			rows.Close()
			return 0, err
		}
		batch = append(batch, u)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	for _, u := range batch {
		if _, err := tx.Exec(SetRolledSpecialtyStmtSql, int(RollSpecialty(r, u.p)), u.id); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(batch), nil
}

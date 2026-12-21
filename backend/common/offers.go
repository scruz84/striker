package common

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel/metric"
)

var ErrInvalidOfferAmount = errors.New("offer amount must be positive")
var ErrInvalidPersonalTerms = errors.New("personal terms must include a positive wage for 1 to " + strconv.Itoa(MaxContractYearsRemaining) + " seasons")
var ErrCannotOfferOnOwnPlayer = errors.New("cannot make an offer on your own player")
var ErrOfferAlreadyExists = errors.New("you already have a pending offer on this player")
var ErrOfferNotFound = errors.New("offer not found")
var ErrNotOfferSender = errors.New("you did not make this offer")
var ErrNotOfferRecipient = errors.New("this offer is not for one of your players")
var ErrOfferNoLongerValid = errors.New("the player no longer belongs to the team this offer was made to")
var ErrPlayerIsFreeAgent = errors.New("player is a free agent - sign them instead of making an offer")
var ErrOfferNegotiationWindow = errors.New("this offer can't be accepted yet - it must stay open for a while so other offers can still come in")
var ErrInvalidOfferNegotiationWindow = errors.New("offer negotiation window must be zero or greater")

const GetOfferNegotiationWindowMinutesStmtSql = "SELECT offer_negotiation_window_minutes FROM season"
const SetOfferNegotiationWindowMinutesStmtSql = "UPDATE season SET offer_negotiation_window_minutes = $1"

// GetOfferNegotiationWindowMinutes returns the admin-configured minimum time (in minutes) a
// transfer offer must sit pending before the receiving team is allowed to accept it (see
// AcceptOffer) - long enough that a seller who lists a player or otherwise attracts interest has
// a real chance to compare multiple offers (see GetOffersReceived, which already lists every
// pending offer on a player from every interested buyer) before locking one in, rather than the
// first offer received winning by default. Rejecting or withdrawing an offer is never gated by
// this - only accepting one is. See handlers.AdminSetOfferNegotiationWindowHandler.
func GetOfferNegotiationWindowMinutes(dbCtx *DatabaseContext) (int, error) {
	var minutes int
	err := dbCtx.Db.QueryRow(GetOfferNegotiationWindowMinutesStmtSql).Scan(&minutes)
	return minutes, err
}

// SetOfferNegotiationWindowMinutes updates the window. Zero is allowed (an offer becomes
// acceptable the instant it's made - the same way MaxFriendliesPerWeek's zero turns friendlies
// off entirely).
func SetOfferNegotiationWindowMinutes(dbCtx *DatabaseContext, minutes int) error {
	if minutes < 0 {
		return ErrInvalidOfferNegotiationWindow
	}
	_, err := dbCtx.Db.Exec(SetOfferNegotiationWindowMinutesStmtSql, minutes)
	return err
}

// offerAcceptableAt is the point in time an offer made at createdAt becomes acceptable, given the
// current negotiation window - pulled out as a pure function (same reasoning as
// canPromoteFromAcademyAt in academy.go) so the rule can be unit tested without a live database,
// and so the frontend can compute the same "available in Xh Ym" moment from an offer's own
// createdAt without a dedicated API field.
func offerAcceptableAt(createdAt time.Time, window time.Duration) time.Time {
	return createdAt.Add(window)
}

// canAcceptOfferAt reports whether an offer made at createdAt can be accepted as of now, given
// the current negotiation window.
func canAcceptOfferAt(createdAt time.Time, now time.Time, window time.Duration) bool {
	return !now.Before(offerAcceptableAt(createdAt, window))
}

// TransferOffer is a pending "scouting" offer - a buyer's proposed price for a specific player,
// plus the personal terms (wage/contract length) they're proposing to the player, made directly
// to whoever currently owns them, independent of whether that player is listed on the open
// market at all. See MakeTransferOffer/AcceptOffer/RejectOffer/WithdrawOffer.
type TransferOffer struct {
	OfferId      int64     `json:"offerId"`
	Player       Player    `json:"player"`
	FromTeamId   int64     `json:"fromTeamId"`
	FromTeamName string    `json:"fromTeamName"`
	ToTeamId     int64     `json:"toTeamId"`
	ToTeamName   string    `json:"toTeamName"`
	Amount       int64     `json:"amount"`
	OfferedWage  int       `json:"offeredWage"`
	OfferedYears int       `json:"offeredYears"`
	CreatedAt    time.Time `json:"createdAt"`
	// AcceptableAt is when this offer's negotiation window (see GetOfferNegotiationWindowMinutes)
	// elapses and the receiving team is allowed to accept it - computed server-side (see
	// offerAcceptableAt) rather than left for the frontend to derive from CreatedAt, so the
	// admin-configurable window's length has one source of truth instead of a duplicated
	// constant on each side.
	AcceptableAt time.Time `json:"acceptableAt"`
	// CounterAmount is the selling club's counter fee, CounteredAt when it was made and
	// CounterExpiresAt when it lapses unanswered (CounteredAt + CounterOfferLifetime) - all three
	// absent on an offer that was never countered. See CounterOffer.
	CounterAmount    *int64     `json:"counterAmount,omitempty"`
	CounteredAt      *time.Time `json:"counteredAt,omitempty"`
	CounterExpiresAt *time.Time `json:"counterExpiresAt,omitempty"`
}

// TransferOfferResult mirrors ContractRenewalOffer/FreeAgentSigningResult's shape - the player
// judges the personal terms (wage/years) on the spot, before the offer ever reaches the selling
// club, so a rejection here costs nothing and reports the player's real expectations immediately
// rather than leaving a doomed offer sitting pending for someone else to eventually decline.
type TransferOfferResult struct {
	Accepted           bool   `json:"accepted"`
	Reason             string `json:"reason,omitempty"`
	ExpectedWage       int    `json:"expectedWage"`
	MaxAcceptableYears int    `json:"maxAcceptableYears"`
	// Only meaningful when Accepted is true - the offer that was actually created.
	OfferId int64 `json:"offerId,omitempty"`
}

const InsertTransferOfferStmtSql = "INSERT INTO transfer_offers (player_id, from_team_id, to_team_id, amount, offered_wage, offered_years, offered_release_clause) " +
	"VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING offer_id"

const GetOffersReceivedStmtSql = "SELECT o.offer_id, o.player_id, o.from_team_id, tf.name, o.to_team_id, tt.name, o.amount, o.offered_wage, o.offered_years, o.created_at, o.counter_amount, o.countered_at " +
	"FROM transfer_offers o JOIN teams tf ON tf.team_id = o.from_team_id JOIN teams tt ON tt.team_id = o.to_team_id " +
	"WHERE o.to_team_id = $1 ORDER BY o.created_at DESC"

const GetOffersSentStmtSql = "SELECT o.offer_id, o.player_id, o.from_team_id, tf.name, o.to_team_id, tt.name, o.amount, o.offered_wage, o.offered_years, o.created_at, o.counter_amount, o.countered_at " +
	"FROM transfer_offers o JOIN teams tf ON tf.team_id = o.from_team_id JOIN teams tt ON tt.team_id = o.to_team_id " +
	"WHERE o.from_team_id = $1 ORDER BY o.created_at DESC"

const GetOfferOwnersStmtSql = "SELECT player_id, from_team_id, to_team_id FROM transfer_offers WHERE offer_id = $1"
const GetOfferOwnersAndAmountStmtSql = "SELECT player_id, from_team_id, to_team_id, amount FROM transfer_offers WHERE offer_id = $1"
const GetOfferForUpdateStmtSql = "SELECT player_id, from_team_id, to_team_id, amount, offered_wage, offered_years, created_at, counter_amount, offered_release_clause FROM transfer_offers WHERE offer_id = $1 " + ForUpdate
const DeleteTransferOfferStmtSql = "DELETE FROM transfer_offers WHERE offer_id = $1"
const DeleteOffersForPlayerStmtSql = "DELETE FROM transfer_offers WHERE player_id = $1"

// team_id is coalesced to 0 - a player can go from owned to a free agent (team_id NULL) while an
// offer on them sits pending (contract expiry, an early release, or AssignTeam reassigning their
// squad), and toTeamId is always a real (non-zero) team id, so the mismatch check below still
// correctly falls through to ErrOfferNoLongerValid instead of crashing on the NULL.
const GetPlayerTeamForUpdateStmtSql = "SELECT COALESCE(team_id, 0) FROM players WHERE player_id = $1 " + ForUpdate

// MakeTransferOffer proposes amount (a fee to the selling club) plus offeredWage/offeredYears (a
// contract to the player) for playerId, wherever they currently play - the offer goes to
// whoever owns them right now (their team_id at the time the offer is made). The player judges
// the personal terms immediately, exactly like MakeContractRenewalOffer's expected-wage/
// age-based-max-years check: if they wouldn't accept, no offer is created at all - there's no
// point spending a transfer fee negotiating with a club over terms the player will never sign.
// Rejects an offer on your own player, on a free agent (see SignFreeAgent - there's nobody to
// pay a fee to, and no team would ever see the offer to accept it), on a player currently out on
// loan (a borrowing team doesn't get to sell what isn't theirs - same rule as
// CreateTransferListing), a duplicate offer from the same team on the same player (enforced by a
// unique constraint), or anything while the transfer window is closed.
func MakeTransferOffer(dbCtx *DatabaseContext, playerId int64, fromTeamId int64, amount int64, offeredWage int, offeredYears int) (*TransferOfferResult, error) {
	return MakeTransferOfferWithClause(dbCtx, playerId, fromTeamId, amount, offeredWage, offeredYears, nil)
}

// MakeTransferOfferWithClause is MakeTransferOffer whose personal terms also carry an optional
// release clause for the player's new contract (nil for none), which lowers the wage he asks.
func MakeTransferOfferWithClause(dbCtx *DatabaseContext, playerId int64, fromTeamId int64, amount int64, offeredWage int, offeredYears int, clause *int64) (*TransferOfferResult, error) {
	if amount <= 0 {
		return nil, ErrInvalidOfferAmount
	}
	if offeredWage <= 0 || offeredYears < 1 || offeredYears > MaxContractYearsRemaining {
		return nil, ErrInvalidPersonalTerms
	}
	if !IsTransferWindowOpen(dbCtx) {
		return nil, ErrTransferWindowClosed
	}
	if !IsTeamSolvent(dbCtx, fromTeamId) {
		return nil, ErrTeamInsolvent
	}

	player, err := GetPlayerById(dbCtx, playerId)
	if err != nil {
		return nil, err
	}
	if player.TeamId == 0 {
		return nil, ErrPlayerIsFreeAgent
	}
	if player.TeamId == fromTeamId {
		return nil, ErrCannotOfferOnOwnPlayer
	}
	onLoan, err := IsPlayerOnActiveLoan(dbCtx, playerId)
	if err != nil {
		return nil, err
	}
	if onLoan {
		return nil, ErrPlayerOnLoan
	}
	if signed, err := IsPlayerPreContracted(dbCtx.Db, playerId); err != nil {
		return nil, err
	} else if signed {
		return nil, ErrPlayerPreContracted
	}

	if err := ValidateReleaseClause(*player, clause); err != nil {
		return nil, err
	}
	expectedWage, maxYears, err := PlayerTermsExpectation(dbCtx, *player, TermsTransfer)
	if err != nil {
		return nil, err
	}
	expectedWage = DiscountedWage(*player, expectedWage, clause, negotiationTier(dbCtx.Db, playerId))
	result := &TransferOfferResult{ExpectedWage: expectedWage, MaxAcceptableYears: maxYears}

	var reasons []string
	if offeredWage < expectedWage {
		reasons = append(reasons, "wage below what they expect")
	}
	if offeredYears > maxYears {
		reasons = append(reasons, "too many seasons for their age")
	}
	if len(reasons) > 0 {
		result.Reason = strings.Join(reasons, "; ")
		return result, nil
	}

	var offerId int64
	err = dbCtx.Db.QueryRow(InsertTransferOfferStmtSql, playerId, fromTeamId, player.TeamId, amount, offeredWage, offeredYears, clauseArg(clause)).Scan(&offerId)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrOfferAlreadyExists
		}
		return nil, err
	}
	if err := LogTransferOfferMade(dbCtx); err != nil {
		log.Errorf("error logging transfer offer activity: %s", err)
	}
	TransferOffersMadeCounter.Add(context.Background(), 1)
	notifyOfferReceived(dbCtx, *player, fromTeamId)

	result.Accepted = true
	result.OfferId = offerId
	return result, nil
}

// notifyOfferReceived tells the owner of player's club that fromTeamId made an offer for him. Best
// effort, like every notification; a CPU club has nobody to tell.
func notifyOfferReceived(dbCtx *DatabaseContext, player Player, fromTeamId int64) {
	buyer, err := GetTeamById(fromTeamId, dbCtx)
	if err != nil {
		log.Errorf("error reading team %d to announce its offer for player %d: %s", fromTeamId, player.Id, err)
		return
	}
	playerName := player.FirstName + " " + player.LastName
	if err := NotifyTeamOwnerWithLink(dbCtx, player.TeamId, NOTIFICATION_TRANSFER, NotificationMessage{
		Text: buyer.TeamName + " made an offer for " + playerName,
		// Named when only CPU clubs' offers were announced; kept because stored notifications use it.
		Key:    "notifications.messages.cpuOfferReceived",
		Params: map[string]any{"team": buyer.TeamName, "player": playerName},
	}, "/transfers?tab=offers"); err != nil {
		log.Errorf("error notifying team %d of an offer for player %d: %s", player.TeamId, player.Id, err)
	}
}

// scanTransferOffers reads every row from a GetOffersReceivedStmtSql/GetOffersSentStmtSql query
// and hydrates each with its full Player - same two-pass pattern (collect rows, then fetch
// players) as GetActiveTransferListings/GetActiveLoanListings.
func scanTransferOffers(dbCtx *DatabaseContext, rows *sql.Rows) ([]TransferOffer, error) {
	defer rows.Close()

	type row struct {
		offer    TransferOffer
		playerId int64
	}
	pending := make([]row, 0)
	for rows.Next() {
		var r row
		var counterAmount sql.NullInt64
		var counteredAt sql.NullTime
		if err := rows.Scan(&r.offer.OfferId, &r.playerId, &r.offer.FromTeamId, &r.offer.FromTeamName,
			&r.offer.ToTeamId, &r.offer.ToTeamName, &r.offer.Amount, &r.offer.OfferedWage, &r.offer.OfferedYears, &r.offer.CreatedAt,
			&counterAmount, &counteredAt); err != nil {
			return nil, err
		}
		if counterAmount.Valid && counteredAt.Valid {
			amount, at, expires := counterAmount.Int64, counteredAt.Time, counteredAt.Time.Add(CounterOfferLifetime)
			r.offer.CounterAmount, r.offer.CounteredAt, r.offer.CounterExpiresAt = &amount, &at, &expires
		}
		pending = append(pending, r)
	}
	rows.Close()

	windowMinutes, err := GetOfferNegotiationWindowMinutes(dbCtx)
	if err != nil {
		return nil, err
	}
	window := time.Duration(windowMinutes) * time.Minute

	offers := make([]TransferOffer, 0, len(pending))
	for _, r := range pending {
		player, err := GetPlayerById(dbCtx, r.playerId)
		if err != nil {
			continue
		}
		r.offer.Player = *player
		r.offer.AcceptableAt = offerAcceptableAt(r.offer.CreatedAt, window)
		offers = append(offers, r.offer)
	}
	return offers, nil
}

// GetOffersReceived lists every pending offer made to teamId (offers on its own players).
func GetOffersReceived(dbCtx *DatabaseContext, teamId int64) ([]TransferOffer, error) {
	rows, err := dbCtx.Db.Query(GetOffersReceivedStmtSql, teamId)
	if err != nil {
		return nil, err
	}
	return scanTransferOffers(dbCtx, rows)
}

// GetOffersSent lists every pending offer teamId has made on other teams' players.
func GetOffersSent(dbCtx *DatabaseContext, teamId int64) ([]TransferOffer, error) {
	rows, err := dbCtx.Db.Query(GetOffersSentStmtSql, teamId)
	if err != nil {
		return nil, err
	}
	return scanTransferOffers(dbCtx, rows)
}

// WithdrawOffer lets the team that made an offer cancel it - allowed regardless of the transfer
// window's state, same as cancelling a listing.
func WithdrawOffer(dbCtx *DatabaseContext, offerId int64, fromTeamId int64) error {
	var playerId, actualFromTeamId, actualToTeamId int64
	err := dbCtx.Db.QueryRow(GetOfferOwnersStmtSql, offerId).Scan(&playerId, &actualFromTeamId, &actualToTeamId)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOfferNotFound
	}
	if err != nil {
		return err
	}
	if actualFromTeamId != fromTeamId {
		return ErrNotOfferSender
	}
	_, err = dbCtx.Db.Exec(DeleteTransferOfferStmtSql, offerId)
	if err != nil {
		return err
	}
	TransferOffersResolvedCounter.Add(context.Background(), 1, metric.WithAttributes(OfferOutcomeAttribute("withdrawn")))
	return nil
}

// RejectOffer lets the team an offer was made to decline it - also allowed regardless of the
// transfer window's state. Notifies the buyer with a link straight back to the player's page, so
// they can open a fresh offer with better terms without having to go find the player again (see
// NotifyTeamOwnerWithLink and PlayerProfileRail's "make offer" button on the frontend).
func RejectOffer(dbCtx *DatabaseContext, offerId int64, toTeamId int64) error {
	var playerId, actualFromTeamId, actualToTeamId, amount int64
	err := dbCtx.Db.QueryRow(GetOfferOwnersAndAmountStmtSql, offerId).Scan(&playerId, &actualFromTeamId, &actualToTeamId, &amount)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOfferNotFound
	}
	if err != nil {
		return err
	}
	if actualToTeamId != toTeamId {
		return ErrNotOfferRecipient
	}
	_, err = dbCtx.Db.Exec(DeleteTransferOfferStmtSql, offerId)
	if err != nil {
		return err
	}
	TransferOffersResolvedCounter.Add(context.Background(), 1, metric.WithAttributes(OfferOutcomeAttribute("rejected")))
	if err := RecordOfferRejection(dbCtx.Db, playerId, actualFromTeamId, amount); err != nil {
		log.Errorf("error recording rejection of offer %d: %s", offerId, err)
	}

	if player, err := GetPlayerById(dbCtx, playerId); err == nil {
		if sellerTeam, err := GetTeamById(toTeamId, dbCtx); err == nil {
			playerName := player.FirstName + " " + player.LastName
			_ = NotifyTeamOwnerWithLink(dbCtx, actualFromTeamId, NOTIFICATION_OFFER_DECLINED, NotificationMessage{
				Text:   sellerTeam.TeamName + " declined your offer for " + playerName,
				Key:    "notifications.messages.offerDeclined",
				Params: map[string]any{"player": playerName, "team": sellerTeam.TeamName},
			}, "/player/"+strconv.FormatInt(playerId, 10)+"?renegotiate=1")
		}
	}

	return nil
}

// AcceptOffer executes the transfer at the offer's amount: moves the player, debits/credits both
// budgets, logs both sides of the ledger, clears the seller's default lineup, and drops every
// other pending offer on the same player (they're all stale once it's sold) plus any open
// listing for it - all atomically (see executeOfferTx). Re-checks that the player still belongs
// to toTeamId (they might have been sold or loaned out since the offer was made) and that the
// buyer can still afford it, since an offer can sit pending for a while before it's acted on.
// Also refuses an offer still inside its admin-configured negotiation window (see
// ErrOfferNegotiationWindow, GetOfferNegotiationWindowMinutes) - rejecting or withdrawing an
// offer is never gated this way, only accepting one, so a seller comparing offers never risks
// losing the ones they'd rather keep open - and an offer the seller already countered (see
// CounterOffer): that one now waits for the buyer, at the counter fee.
func AcceptOffer(dbCtx *DatabaseContext, offerId int64, toTeamId int64) error {
	if !IsTransferWindowOpen(dbCtx) {
		return ErrTransferWindowClosed
	}

	windowMinutes, err := GetOfferNegotiationWindowMinutes(dbCtx)
	if err != nil {
		return err
	}
	window := time.Duration(windowMinutes) * time.Minute

	tx, err := dbCtx.Db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	offer, err := lockOffer(tx, offerId)
	if err != nil {
		return err
	}
	if offer.toTeamId != toTeamId {
		return ErrNotOfferRecipient
	}
	if offer.counterAmount.Valid {
		return ErrOfferCountered
	}
	if !canAcceptOfferAt(offer.createdAt, time.Now(), window) {
		return ErrOfferNegotiationWindow
	}

	done, err := executeOfferTx(dbCtx, tx, offer, offer.amount)
	if err != nil {
		return err
	}
	return finishOfferTransfer(dbCtx, tx, done, "accepted")
}

// lockedOffer is a transfer_offers row read under its row lock (see lockOffer).
type lockedOffer struct {
	offerId       int64
	playerId      int64
	fromTeamId    int64
	toTeamId      int64
	amount        int64
	offeredWage   int
	offeredYears  int
	createdAt     time.Time
	counterAmount sql.NullInt64
	// offeredClause is the release clause the player's new contract carries (NULL for none).
	offeredClause sql.NullInt64
}

// lockOffer reads offerId FOR UPDATE inside tx - ErrOfferNotFound when it is gone, which is also
// what a second caller sees after waiting on the lock of one that completed the transfer (the
// row is deleted with it).
func lockOffer(tx *sql.Tx, offerId int64) (*lockedOffer, error) {
	o := &lockedOffer{offerId: offerId}
	err := tx.QueryRow(GetOfferForUpdateStmtSql, offerId).Scan(&o.playerId, &o.fromTeamId, &o.toTeamId, &o.amount,
		&o.offeredWage, &o.offeredYears, &o.createdAt, &o.counterAmount, &o.offeredClause)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrOfferNotFound
	}
	if err != nil {
		return nil, err
	}
	return o, nil
}

// completedOfferTransfer is what executeOfferTx did inside the transaction, for
// finishOfferTransfer to commit and announce.
type completedOfferTransfer struct {
	offer      *lockedOffer
	fee        int64
	playerName string
	buyerName  string
	sellerName string
	flows      LedgerFlows
	// keyPlayer is whether the player was one of the seller's key players (see IsKeyPlayer),
	// judged from the squad before the move - a domestic sale of one feeds the pair's rivalry.
	keyPlayer bool
	// preContractBuyers are the clubs whose pending pre-contract offers on him the sale cancelled.
	preContractBuyers []int64
}

// executeOfferTx is the transfer behind an accepted offer or an accepted counter-offer, at fee,
// inside tx (whose offer row the caller already locked): it re-checks under lock that the player
// still belongs to the seller and that the buyer can pay fee, then moves the money and the player
// with the personal terms the player agreed to when the offer was made, writes both ledger rows,
// and drops every pending offer and listing on him. Nothing is committed here.
func executeOfferTx(dbCtx *DatabaseContext, tx *sql.Tx, offer *lockedOffer, fee int64) (*completedOfferTransfer, error) {
	playerId, fromTeamId, toTeamId := offer.playerId, offer.fromTeamId, offer.toTeamId

	var currentOwnerTeamId int64
	if err := tx.QueryRow(GetPlayerTeamForUpdateStmtSql, playerId).Scan(&currentOwnerTeamId); err != nil {
		return nil, err
	}
	if currentOwnerTeamId != toTeamId {
		return nil, ErrOfferNoLongerValid
	}

	var buyerBudget int64
	if err := tx.QueryRow(GetTeamBudgetStmtSql+" "+ForUpdate, fromTeamId).Scan(&buyerBudget); err != nil {
		return nil, err
	}
	if buyerBudget < fee {
		return nil, ErrInsufficientBudget
	}

	player, err := GetPlayerById(dbCtx, playerId)
	if err != nil {
		return nil, err
	}
	buyerTeam, err := GetTeamById(fromTeamId, dbCtx)
	if err != nil {
		return nil, err
	}
	sellerTeam, err := GetTeamById(toTeamId, dbCtx)
	if err != nil {
		return nil, err
	}
	keyPlayer := isKeyPlayerOf(dbCtx, toTeamId, playerId)

	if _, err := tx.Exec(UpdateTeamBudgetStmtSql, -fee, fromTeamId); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(UpdateTeamBudgetStmtSql, fee, toTeamId); err != nil {
		return nil, err
	}
	if err := movePlayerToTeam(tx, fromTeamId, playerId); err != nil {
		return nil, err
	}
	if err := RecordPlayerClubHistory(tx, playerId, fromTeamId); err != nil {
		return nil, err
	}
	if err := RecordPlayerTransfer(tx, playerId, toTeamId, fromTeamId, fee, PLAYER_TRANSFER_OFFER); err != nil {
		return nil, err
	}
	// Applies the personal terms the player already agreed to when this offer was made (see
	// MakeTransferOffer) - not re-judged against their expectations here, the same way an
	// accepted contract renewal offer's terms aren't re-litigated later.
	var clause any
	if offer.offeredClause.Valid {
		clause = offer.offeredClause.Int64
	}
	if _, err := tx.Exec(ApplyRenewalOfferStmtSql, offer.offeredYears, offer.offeredWage, playerId, clause); err != nil {
		return nil, err
	}
	if err := removePlayerFromTeamLineupsTx(tx, playerId, toTeamId); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(DeleteOffersForPlayerStmtSql, playerId); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(DeleteTransferListingByPlayerAndTeamStmtSql, playerId, toTeamId); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(DeleteLoanListingByPlayerAndTeamStmtSql, playerId, toTeamId); err != nil {
		return nil, err
	}
	// Sold: every pending pre-contract offer on him is off (openspec/specs/pre-contracts).
	preContractBuyers, err := cancelPendingPreContracts(tx, playerId)
	if err != nil {
		return nil, err
	}

	done := &completedOfferTransfer{preContractBuyers: preContractBuyers, offer: offer, fee: fee, playerName: player.FirstName + " " + player.LastName,
		buyerName: buyerTeam.TeamName, sellerName: sellerTeam.TeamName, keyPlayer: keyPlayer}
	if err := insertLedgerRow(tx, &done.flows, fromTeamId, -fee, TRANSACTION_TRANSFER_OUT,
		"Bought "+done.playerName+" from "+done.sellerName, playerId); err != nil {
		return nil, err
	}
	if err := insertLedgerRow(tx, &done.flows, toTeamId, fee, TRANSACTION_TRANSFER_IN,
		"Sold "+done.playerName+" to "+done.buyerName, playerId); err != nil {
		return nil, err
	}
	return done, nil
}

// finishOfferTransfer commits what executeOfferTx did, then records it and tells both owners
// (best-effort, after the commit). outcome labels TransferOffersResolvedCounter.
func finishOfferTransfer(dbCtx *DatabaseContext, tx *sql.Tx, done *completedOfferTransfer, outcome string) error {
	if err := tx.Commit(); err != nil {
		return err
	}
	done.flows.Commit(context.Background())
	notifyPreContractsCancelled(dbCtx, done.offer.playerId, done.preContractBuyers)

	RecordTransferCompleted(context.Background(), done.fee)
	TransferOffersResolvedCounter.Add(context.Background(), 1, metric.WithAttributes(OfferOutcomeAttribute(outcome)))

	_ = NotifyTeamOwner(dbCtx, done.offer.toTeamId, NOTIFICATION_TRANSFER, NotificationMessage{
		Text:   "Sold " + done.playerName + " to " + done.buyerName,
		Key:    "notifications.messages.transferSold",
		Params: map[string]any{"player": done.playerName, "team": done.buyerName},
	})
	_ = NotifyTeamOwner(dbCtx, done.offer.fromTeamId, NOTIFICATION_TRANSFER, NotificationMessage{
		Text:   "Bought " + done.playerName + " from " + done.sellerName,
		Key:    "notifications.messages.transferBought",
		Params: map[string]any{"player": done.playerName, "team": done.sellerName},
	})
	NotifyWatchers(dbCtx, done.offer.playerId, WatchEventMoved, done.buyerName, 0, done.offer.toTeamId, done.offer.fromTeamId)
	if done.keyPlayer {
		AddRivalryEvent(dbCtx, done.offer.toTeamId, done.offer.fromTeamId, RivalryKeyPlayerSalePoints)
	}
	return nil
}

// isKeyPlayerOf reports whether playerId is one of teamId's key players (see IsKeyPlayer), from its
// squad as it stands; false when the squad can't be read - only a rivalry depends on it.
func isKeyPlayerOf(dbCtx *DatabaseContext, teamId int64, playerId int64) bool {
	squad, err := GetPlayersFromTeamId(dbCtx, teamId)
	if err != nil {
		log.Errorf("error reading the squad of team %d to judge a sale: %s", teamId, err)
		return false
	}
	return IsKeyPlayer(*squad, playerId)
}

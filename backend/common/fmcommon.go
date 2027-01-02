package common

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"runtime"
	"strconv"
	"sync"
)

type DatabaseDetails struct {
	Host     string
	Port     int
	User     string
	Password string
	DbName   string
	SslMode  string
}

type DatabaseContext struct {
	Db            *sql.DB
	PreparedStmts map[string]*sql.Stmt
	ObjectCache   Cache
	LiveHub       *LiveMatchHub
	// Presence is who is online; only --svc records it.
	Presence *Presence
	// Maintenance is this process's view of the maintenance state; only --svc keeps it up to date.
	Maintenance *MaintenanceWatcher
}

func OpenDatabase(details DatabaseDetails) (*DatabaseContext, error) {
	conn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s", details.Host, details.Port,
		details.User, details.Password, details.DbName, details.SslMode)

	db, err := sql.Open("pgx", conn)
	db.SetMaxIdleConns(20)
	db.SetMaxOpenConns(50)

	return &DatabaseContext{Db: db,
		PreparedStmts: make(map[string]*sql.Stmt),
		ObjectCache:   NewRedisCache(),
		LiveHub:       NewLiveMatchHub(),
		Presence:      NewPresence(),
		Maintenance:   NewMaintenanceWatcher()}, err
}

func StringToInt64(val string) (int64, error) {
	return strconv.ParseInt(val, 10, 64)
}

// PlayerWageFromSkills derives a per-match wage from a player's core skills - higher-rated
// players cost more to keep. Used both at squad creation and when player progression
// (see engine season rollover) drifts a player's attributes.
//
// WagePerSkillPointNumerator/Denominator replace the old flat WagePerSkillPoint = 5: that rate
// was calibrated for a wage bill charged once per real calendar week (see teams.budget's comment
// in resources/sql/init.sql, still "~28,350/week" for an average 18-player squad), but
// engine.PayMatchdayWages now charges the full bill once per round instead, and the default
// league schedule (common.DefaultMatchScheduleWeekdaysMask) plays a round every day of the week.
// Left at 5, that turned a ~28,350/week payroll into up to 7x that per real week, without any
// matching rise on the income side - dividing by 7 here keeps a squad's weekly wage total close to
// its original, intended figure under the default daily schedule.
const WagePerSkillPointNumerator = 5
const WagePerSkillPointDenominator = 7

func PlayerWageFromSkills(goalKeeper, defense, lateral, pass, midfield, dribbling, shot int) int {
	return (goalKeeper + defense + lateral + pass + midfield + dribbling + shot) * WagePerSkillPointNumerator / WagePerSkillPointDenominator
}

// https://github.com/golang/net/blob/6fe76317780b8d2ed1fdd43e5fb8eaf5c584f5d2/gotrack.go
var goroutineSpace = []byte("goroutine ")

var littleBuf = sync.Pool{
	New: func() interface{} {
		buf := make([]byte, 64)
		return &buf
	},
}

func CurGoroutineID() uint64 {
	bp := littleBuf.Get().(*[]byte)
	defer littleBuf.Put(bp)
	b := *bp
	b = b[:runtime.Stack(b, false)]
	// Parse the 4707 otu of "goroutine 4707 ["
	b = bytes.TrimPrefix(b, goroutineSpace)
	i := bytes.IndexByte(b, ' ')
	if i < 0 {
		panic(fmt.Sprintf("No space found in %q", b))
	}
	b = b[:i]
	n, err := parseUintBytes(b, 10, 64)
	if err != nil {
		panic(fmt.Sprintf("Failed to parse goroutine ID out of %q: %v", b, err))
	}
	return n
}

// parseUintBytes is like strconv.ParseUint, but using a []byte.
func parseUintBytes(s []byte, base int, bitSize int) (n uint64, err error) {
	var cutoff, maxVal uint64

	if bitSize == 0 {
		bitSize = int(strconv.IntSize)
	}

	s0 := s
	switch {
	case len(s) < 1:
		err = strconv.ErrSyntax
		goto Error

	case 2 <= base && base <= 36:
		// valid base; nothing to do

	case base == 0:
		// Look for octal, hex prefix.
		switch {
		case s[0] == '0' && len(s) > 1 && (s[1] == 'x' || s[1] == 'X'):
			base = 16
			s = s[2:]
			if len(s) < 1 {
				err = strconv.ErrSyntax
				goto Error
			}
		case s[0] == '0':
			base = 8
		default:
			base = 10
		}

	default:
		err = errors.New("invalid base " + strconv.Itoa(base))
		goto Error
	}

	n = 0
	cutoff = cutoff64(base)
	maxVal = 1<<uint(bitSize) - 1

	for i := 0; i < len(s); i++ {
		var v byte
		d := s[i]
		switch {
		case '0' <= d && d <= '9':
			v = d - '0'
		case 'a' <= d && d <= 'z':
			v = d - 'a' + 10
		case 'A' <= d && d <= 'Z':
			v = d - 'A' + 10
		default:
			n = 0
			err = strconv.ErrSyntax
			goto Error
		}
		if int(v) >= base {
			n = 0
			err = strconv.ErrSyntax
			goto Error
		}

		if n >= cutoff {
			// n*base overflows
			n = 1<<64 - 1
			err = strconv.ErrRange
			goto Error
		}
		n *= uint64(base)

		n1 := n + uint64(v)
		if n1 < n || n1 > maxVal {
			// n+v overflows
			n = 1<<64 - 1
			err = strconv.ErrRange
			goto Error
		}
		n = n1
	}

	return n, nil

Error:
	return n, &strconv.NumError{Func: "ParseUint", Num: string(s0), Err: err}
}

// Return the first number n such that n*base >= 1<<64.
func cutoff64(base int) uint64 {
	if base < 2 {
		return 0
	}
	return (1<<64-1)/uint64(base) + 1
}

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

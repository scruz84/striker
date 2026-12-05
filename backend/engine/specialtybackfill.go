package engine

import (
	"github.com/scruz84/striker/common"
	log "github.com/sirupsen/logrus"
)

// BackfillPlayerSpecialties gives every player created before specialties shipped (stored as -1 by
// init125) his one-time specialty roll, in batches (openspec player-specialties "Backfill of
// existing players"). It runs at engine start; a player is locked FOR UPDATE SKIP LOCKED while he
// is rolled, so replicas starting together roll each player exactly once, and once nobody is left
// unrolled it costs one empty query. Returns how many players this call rolled.
func BackfillPlayerSpecialties(dbCtx *common.DatabaseContext) int {
	rolled := 0
	for {
		n, err := common.BackfillPlayerSpecialtiesBatch(dbCtx, common.GlobalSpecialtyRand, common.SpecialtyBackfillBatchSize)
		if err != nil {
			log.Errorf("error rolling specialties for existing players: %s", err)
			return rolled
		}
		if n == 0 {
			break
		}
		rolled += n
	}
	if rolled > 0 {
		log.Infof("rolled specialties for %d existing players", rolled)
	}
	return rolled
}

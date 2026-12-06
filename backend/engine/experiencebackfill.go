package engine

import (
	"github.com/scruz84/striker/common"
	log "github.com/sirupsen/logrus"
)

// BackfillPlayerExperienceLeadership gives every player created before experience and leadership shipped
// (stored as -1 by init126) his leadership roll and his starting experience, in batches (openspec
// player-leadership "Existing players get a leadership once", player-experience "Starting experience").
// It runs at engine start; a player is locked FOR UPDATE SKIP LOCKED while he is rolled, so replicas
// starting together roll each player exactly once, and once nobody is left unrolled it costs one empty
// query. Returns how many players this call rolled.
func BackfillPlayerExperienceLeadership(dbCtx *common.DatabaseContext) int {
	rolled := 0
	for {
		n, err := common.BackfillPlayerExperienceLeadershipBatch(dbCtx, common.GlobalRand, common.ExperienceBackfillBatchSize)
		if err != nil {
			log.Errorf("error rolling leadership and experience for existing players: %s", err)
			return rolled
		}
		if n == 0 {
			break
		}
		rolled += n
	}
	if rolled > 0 {
		log.Infof("rolled leadership and experience for %d existing players", rolled)
	}
	return rolled
}

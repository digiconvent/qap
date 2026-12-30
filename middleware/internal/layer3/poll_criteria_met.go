package layer3

import (
	"github.com/digiconvent/qap/middleware/internal/concepts"
	"github.com/digiconvent/qap/middleware/internal/layer4"
)

func criteriaMet(policy concepts.Policy, favour int, participation int, voterCount int) bool {
	quorumMet := policy.Quorum == nil || reaches(participation, *policy.Quorum, voterCount)
	return quorumMet && favour >= layer4.RequiredFavourCount(policy.FavourThreshold, voterCount)
}

package layer3

import (
	"github.com/digiconvent/qap/middleware/internal/concepts"
	"github.com/digiconvent/qap/middleware/internal/layer4"
)

func criteriaOutOfReach(policy concepts.Policy, counts layer4.Counts, undecided int, voterCount int) bool {
	silenceCanPass := policy.ExtensionSeconds != nil && counts.Against == 0
	return policy.DeadlineSeconds != nil && !silenceCanPass && !criteriaMet(policy, counts.Favour+undecided, counts.Participation+undecided, voterCount)
}

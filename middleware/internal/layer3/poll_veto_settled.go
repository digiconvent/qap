package layer3

import "github.com/digiconvent/qap/middleware/internal/concepts"

func vetoSettled(policy concepts.Policy, possibleAgainst int, voterCount int, deadlinePassed bool) bool {
	if deadlinePassed || !vetoed(policy, voterCount, voterCount) {
		return true
	}
	return policy.DeadlineSeconds == nil && !vetoed(policy, possibleAgainst, voterCount)
}

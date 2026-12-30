package layer3

import "github.com/digiconvent/qap/middleware/internal/concepts"

func vetoed(policy concepts.Policy, against int, voterCount int) bool {
	return policy.AgainstThreshold != nil && *policy.AgainstThreshold != 0 && reaches(against, *policy.AgainstThreshold, voterCount)
}

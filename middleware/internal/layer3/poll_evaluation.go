package layer3

import (
	"github.com/digiconvent/qap/middleware/internal/concepts"
	"github.com/digiconvent/qap/middleware/internal/layer4"
)

func reaches(votes int, threshold int, voterCount int) bool {
	needed, satisfiable := layer4.RequiredCount(threshold, voterCount)
	return satisfiable && votes >= needed
}

func EvaluatePoll(s concepts.Submission, voterCount int, now int64) string {
	counts := layer4.CountVotes(s)
	policy := s.Policy
	undecided := max(voterCount-counts.Favour-counts.Against, 0)
	if vetoed(policy, counts.Against, voterCount) {
		return concepts.Rejected
	}
	deadlinePassed := layer4.DeadlinePassed(s.When, policy.DeadlineSeconds, now)
	if criteriaMet(policy, counts.Favour, counts.Participation, voterCount) && vetoSettled(policy, counts.Against+undecided, voterCount, deadlinePassed) {
		return concepts.Executed
	}
	if !deadlinePassed {
		if criteriaOutOfReach(policy, counts, undecided, voterCount) {
			return concepts.Rejected
		}
		return concepts.Pending
	}
	if policy.ExtensionSeconds == nil || counts.Against > 0 {
		return concepts.Rejected
	}
	if layer4.ExtensionPassed(s.When, policy.DeadlineSeconds, policy.ExtensionSeconds, now) {
		return concepts.Executed
	}
	return concepts.Pending
}

package layer4

import "github.com/digiconvent/qap/middleware/internal/concepts"

func GrantFrom(policy concepts.Policy, now int64) (concepts.Grant, bool) {
	var grant concepts.Grant
	if policy.ReadCount != nil {
		left := *policy.ReadCount - 1
		grant.ReadsLeft = &left
	}
	if policy.ReadSeconds != nil {
		until := now + int64(*policy.ReadSeconds)
		grant.Until = &until
	}
	return grant, GrantUsable(grant, now)
}

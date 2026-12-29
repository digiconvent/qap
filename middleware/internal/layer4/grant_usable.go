package layer4

import "github.com/digiconvent/qap/middleware/internal/concepts"

func GrantUsable(grant concepts.Grant, now int64) bool {
	if grant.ReadsLeft == nil && grant.Until == nil {
		return false
	}
	if grant.ReadsLeft != nil && *grant.ReadsLeft <= 0 {
		return false
	}
	return grant.Until == nil || now < *grant.Until
}

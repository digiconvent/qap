package rules_test

import (
	"testing"
	"time"

	qap "github.com/digiconvent/qap/middleware"
	. "github.com/digiconvent/qap/middleware/tests/harness"
)

func readings(n int) *int {
	return &n
}

func TestReadGrant_CountedReads(t *testing.T) {
	realm := New(t)
	realm.SetPolicies("iam.user.history", qap.Policy{Id: "three reads", Name: "three reads", Groups: []string{Fellowship}, FavourThreshold: 1, ReadCount: readings(3)})
	samwise := realm.As("samwise")

	Expect(t, samwise.Request(FrodosHistory, nil, "").Status == 406, "samwise should ask before his first read")
	proposed := samwise.Proposes(FrodosHistory, qap.Policy{Id: "three reads"}, "")
	Expect(t, proposed.Resolution() == "executed", "proposed: %s", proposed.Raw)

	grant, _ := samwise.Discovers(FrodosHistory).Body["grant"].(map[string]any)
	Expect(t, grant["reads_left"] == float64(2), "grant: %v", grant)
	for range 2 {
		read := samwise.Request(FrodosHistory, nil, "")
		Expect(t, read.Status == 200 && read.Body["user"] == "frodo", "read: %d %s", read.Status, read.Raw)
	}
	Expect(t, samwise.Request(FrodosHistory, nil, "").Status == 406, "samwise's reads should have run out")
	Expect(t, realm.As("frodo").Request(FrodosHistory, nil, "").Status == 406, "frodo holds no grant")
}

func TestReadGrant_TimedReads(t *testing.T) {
	realm := New(t)
	realm.SetPolicies("iam.user.history", qap.Policy{Id: "a minute", Name: "a minute", Groups: []string{Fellowship}, FavourThreshold: 1, ReadSeconds: readings(60)})
	samwise := realm.As("samwise")
	samwise.Proposes(FrodosHistory, qap.Policy{Id: "a minute"}, "")

	realm.Waits(59 * time.Second)
	Expect(t, samwise.Request(FrodosHistory, nil, "").Status == 200, "samwise should read within the minute")
	realm.Waits(time.Second)
	Expect(t, samwise.Request(FrodosHistory, nil, "").Status == 406, "samwise's minute should be over")
}

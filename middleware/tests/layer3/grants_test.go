package layer3_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/digiconvent/qap/middleware/internal/concepts"
	"github.com/digiconvent/qap/middleware/internal/layer3"
)

func reads(n int) *int {
	return &n
}

func approvedRead(policy concepts.Policy) concepts.Submission {
	return concepts.Submission{Method: http.MethodGet, Author: "samwise", Permission: "iam.user.history", Policy: policy, Result: &concepts.Result{Status: 200}}
}

type movingClock struct {
	at int64
}

func (c *movingClock) now() time.Time {
	return time.Unix(c.at, 0)
}

func TestGrants_CountedReadsRunOut(t *testing.T) {
	clock := &movingClock{at: 100}
	grants := layer3.NewGrants(clock.now)
	grants.Give(approvedRead(concepts.Policy{ReadCount: reads(3)}), 100)

	for i := range 2 {
		if !grants.Use("samwise", []string{"iam.user.history"}) {
			t.Fatalf("read %d: expected the grant to cover it", i+2)
		}
	}
	if grants.Use("samwise", []string{"iam.user.history"}) {
		t.Fatal("expected the fourth read to need a new submission")
	}
}

func TestGrants_TimedReadsExpire(t *testing.T) {
	clock := &movingClock{at: 100}
	grants := layer3.NewGrants(clock.now)
	grants.Give(approvedRead(concepts.Policy{ReadSeconds: reads(60)}), 100)

	clock.at = 159
	if grant, held := grants.Find("samwise", []string{"iam.user.history"}); !held || *grant.Until != 160 {
		t.Fatalf("expected a grant until 160, got %+v %v", grant, held)
	}
	if !grants.Use("samwise", []string{"iam.user.history"}) {
		t.Fatal("expected a read within the time")
	}
	clock.at = 160
	if grants.Use("samwise", []string{"iam.user.history"}) {
		t.Fatal("expected the grant to have expired")
	}
}

func TestGrants_FindReportsNoExpiredGrant(t *testing.T) {
	clock := &movingClock{at: 100}
	grants := layer3.NewGrants(clock.now)
	grants.Give(approvedRead(concepts.Policy{ReadSeconds: reads(60)}), 100)

	clock.at = 160
	if _, held := grants.Find("samwise", []string{"iam.user.history"}); held {
		t.Fatal("expected an expired grant to be gone")
	}
	clock.at = 100
	if _, held := grants.Find("samwise", []string{"iam.user.history"}); held {
		t.Fatal("expected the expired grant to have been forgotten")
	}
}

func TestGrants_BelongToTheAuthorAndThePermission(t *testing.T) {
	grants := layer3.NewGrants((&movingClock{at: 100}).now)
	grants.Give(approvedRead(concepts.Policy{ReadCount: reads(5)}), 100)

	if grants.Use("frodo", []string{"iam.user.history"}) || grants.Use("samwise", []string{"iam.user.delete"}) {
		t.Fatal("expected no grant for another user or another permission")
	}
}

func TestGrants_OnlyApprovedReadsUnderAReadPolicyGrant(t *testing.T) {
	grants := layer3.NewGrants((&movingClock{at: 100}).now)
	write := approvedRead(concepts.Policy{ReadCount: reads(5)})
	write.Method = http.MethodPost
	failed := approvedRead(concepts.Policy{ReadCount: reads(5)})
	failed.Result = &concepts.Result{Status: 404}
	for _, s := range []concepts.Submission{write, failed, approvedRead(concepts.Policy{}), approvedRead(concepts.Policy{ReadCount: reads(1)})} {
		grants.Give(s, 100)
	}
	if _, held := grants.Find("samwise", []string{"iam.user.history"}); held {
		t.Fatal("expected no grant")
	}
}

package layer3

import (
	"sync"
	"time"

	"github.com/digiconvent/qap/middleware/internal/concepts"
)

type grantKey struct {
	user       string
	permission string
}

type Grants struct {
	mutex  sync.Mutex
	now    func() time.Time
	grants map[grantKey]concepts.Grant
}

func NewGrants(now func() time.Time) *Grants {
	return &Grants{now: now, grants: map[grantKey]concepts.Grant{}}
}

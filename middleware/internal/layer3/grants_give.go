package layer3

import (
	"net/http"

	"github.com/digiconvent/qap/middleware/internal/concepts"
	"github.com/digiconvent/qap/middleware/internal/layer4"
)

func (g *Grants) Give(s concepts.Submission, now int64) {
	if s.Method != http.MethodGet || s.Result == nil || s.Result.Status < 200 || s.Result.Status > 299 {
		return
	}
	grant, usable := layer4.GrantFrom(s.Policy, now)
	if !usable {
		return
	}
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.grants[grantKey{user: s.Author, permission: s.Permission}] = grant
}

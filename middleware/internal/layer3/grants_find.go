package layer3

import (
	"github.com/digiconvent/qap/middleware/internal/concepts"
	"github.com/digiconvent/qap/middleware/internal/layer4"
)

func (g *Grants) Find(user string, permissions []string) (concepts.Grant, bool) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	now := g.now().Unix()
	for _, permission := range permissions {
		key := grantKey{user: user, permission: permission}
		grant, held := g.grants[key]
		if !held {
			continue
		}
		if layer4.GrantUsable(grant, now) {
			return grant, true
		}
		delete(g.grants, key)
	}
	return concepts.Grant{}, false
}

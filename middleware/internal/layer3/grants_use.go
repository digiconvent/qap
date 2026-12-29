package layer3

import "github.com/digiconvent/qap/middleware/internal/layer4"

func (g *Grants) Use(user string, permissions []string) bool {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	now := g.now().Unix()
	for _, permission := range permissions {
		key := grantKey{user: user, permission: permission}
		grant, held := g.grants[key]
		if !held {
			continue
		}
		if !layer4.GrantUsable(grant, now) {
			delete(g.grants, key)
			continue
		}
		if grant.ReadsLeft != nil {
			left := *grant.ReadsLeft - 1
			grant.ReadsLeft = &left
		}
		g.grants[key] = grant
		return true
	}
	return false
}

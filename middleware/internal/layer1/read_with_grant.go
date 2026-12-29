package layer1

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
)

func (g *guard) readWithGrant(ctx fiber.Ctx, permissions []string) bool {
	user := g.dependencies.CurrentUser(ctx)
	if ctx.Method() != http.MethodGet || user == "" {
		return false
	}
	resolved, ok := resolvePermissions(ctx, permissions)
	return ok && g.dependencies.UseGrant(user, resolved)
}

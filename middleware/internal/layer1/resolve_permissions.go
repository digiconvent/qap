package layer1

import (
	"strings"

	"github.com/digiconvent/qap/middleware/internal/layer4"
	"github.com/gofiber/fiber/v3"
)

func resolvePermissions(ctx fiber.Ctx, permissions []string) ([]string, bool) {
	param := func(key string) string { return ctx.Params(key) }
	resolved := make([]string, 0, len(permissions))
	for _, permission := range permissions {
		value, ok := layer4.ResolvePermission(permission, param)
		if !ok {
			return nil, false
		}
		resolved = append(resolved, strings.Clone(value))
	}
	return resolved, true
}

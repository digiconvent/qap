package layer4

import (
	"github.com/digiconvent/qap/middleware/internal/concepts"
	"github.com/gofiber/fiber/v3"
)

func WriteResult(ctx fiber.Ctx, result concepts.Result) error {
	for name, value := range result.Headers {
		ctx.Set(name, value)
	}
	if result.Status >= 400 {
		return concepts.SendProblem(ctx, result.Status, problemBody(result.Body))
	}
	ctx.Status(result.Status)
	switch body := result.Body.(type) {
	case nil:
		return nil
	case string:
		return ctx.SendString(body)
	case []byte:
		return ctx.Send(body)
	}
	return ctx.JSON(result.Body)
}

func problemBody(body any) map[string]any {
	switch b := body.(type) {
	case map[string]any:
		return b
	case map[string]string:
		converted := make(map[string]any, len(b))
		for key, value := range b {
			converted[key] = value
		}
		return converted
	case string:
		return map[string]any{"error": b}
	default:
		return nil
	}
}

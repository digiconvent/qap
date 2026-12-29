package concepts

import (
	"encoding/json"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

func Problem(status int, body map[string]any) map[string]any {
	problem := map[string]any{
		"type":   "about:blank",
		"title":  http.StatusText(status),
		"status": status,
	}
	for key, value := range body {
		if key == "error" {
			problem["detail"] = value
			continue
		}
		problem[key] = value
	}
	return problem
}

func SendProblem(ctx fiber.Ctx, status int, body map[string]any) error {
	raw, err := json.Marshal(Problem(status, body))
	if err != nil {
		return err
	}
	ctx.Status(status)
	ctx.Set(fiber.HeaderContentType, "application/problem+json")
	return ctx.Send(raw)
}

package layer4_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/digiconvent/qap/middleware/internal/concepts"
	"github.com/digiconvent/qap/middleware/internal/layer4"
	"github.com/gofiber/fiber/v3"
)

func written(t *testing.T, result concepts.Result) (*http.Response, string) {
	t.Helper()
	app := fiber.New()
	app.Get("/", func(ctx fiber.Ctx) error { return layer4.WriteResult(ctx, result) })
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	return resp, string(body)
}

// a result is written with its status and headers, and its body as text, bytes, json or nothing
func TestWriteResult(t *testing.T) {
	cases := []struct {
		body any
		want string
	}{
		{nil, ""},
		{"plain text", "plain text"},
		{[]byte("raw bytes"), "raw bytes"},
		{map[string]any{"title": "There and Back Again"}, `{"title":"There and Back Again"}`},
	}
	for _, c := range cases {
		resp, body := written(t, concepts.Result{Status: 201, Headers: map[string]string{"X-Book": "red"}, Body: c.body})
		if resp.StatusCode != 201 || resp.Header.Get("X-Book") != "red" || body != c.want {
			t.Errorf("%v: got %d %q %q", c.body, resp.StatusCode, resp.Header.Get("X-Book"), body)
		}
	}
}

// a result with an error status is written as an RFC 9457 problem, whatever shape the host handed it
func TestWriteResult_ErrorStatusIsWrittenAsAProblem(t *testing.T) {
	cases := []struct {
		body any
		want string
	}{
		{"book not found", "book not found"},
		{map[string]string{"error": "book not found"}, "book not found"},
		{map[string]any{"error": "book not found", "hint": "check the id"}, "book not found"},
	}
	for _, c := range cases {
		resp, body := written(t, concepts.Result{Status: 404, Body: c.body})
		var problem map[string]any
		if err := json.Unmarshal([]byte(body), &problem); err != nil {
			t.Fatalf("%v: body is not json: %s", c.body, body)
		}
		if resp.StatusCode != 404 || resp.Header.Get("Content-Type") != "application/problem+json" || problem["detail"] != c.want || problem["status"] != float64(404) {
			t.Errorf("%v: got %d %q %v", c.body, resp.StatusCode, resp.Header.Get("Content-Type"), problem)
		}
	}
	if _, body := written(t, concepts.Result{Status: 404, Body: map[string]any{"error": "book not found", "hint": "check the id"}}); !strings.Contains(body, `"hint":"check the id"`) {
		t.Errorf("extension field dropped: %s", body)
	}
}

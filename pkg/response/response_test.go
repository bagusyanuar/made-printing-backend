package response_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

func TestResponseJSONOutputs(t *testing.T) {
	app := fiber.New()

	app.Get("/fail", func(c fiber.Ctx) error {
		return response.Fail(c, fiber.StatusNotFound, "USER_NOT_FOUND", "user with id 123 was not found")
	})

	app.Post("/validation-error", func(c fiber.Ctx) error {
		type Req struct {
			Email    string `json:"email" validate:"required,email"`
			Password string `json:"password" validate:"required,strongpassword"`
		}
		var req Req
		_ = c.Bind().Body(&req)
		if ok, err := response.ValidateOrFail(c, req); !ok {
			return err
		}
		return response.Success(c, fiber.StatusOK, "ok", nil)
	})

	t.Run("fail output", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/fail", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != fiber.StatusNotFound {
			t.Errorf("expected 404, got %d", resp.StatusCode)
		}
		var body map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["success"] != false {
			t.Errorf("expected success=false, got %v", body["success"])
		}
	})

	t.Run("validation output", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/validation-error", nil)
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != fiber.StatusUnprocessableEntity {
			t.Errorf("expected 422, got %d", resp.StatusCode)
		}
	})
}

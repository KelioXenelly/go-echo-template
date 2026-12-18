package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/internal/config"
	"backend/pkg/respond"

	"github.com/labstack/echo/v4"
)

func setupTestApp() *App {
	config.Envs = config.AppConfig{
		AppName:            "Go Echo Template",
		AppVersion:         "1.0.0",
		AppPort:            "8080",
		AppEnv:             "testing",
		CORSAllowedOrigins: []string{"http://localhost:3000"},
		SessionCookieName:  "app_session",
	}
	return NewApp(nil)
}

func TestIndexRoute(t *testing.T) {
	a := setupTestApp()
	req := httptest.NewRequest(http.MethodGet, "/api/v1", nil)
	rec := httptest.NewRecorder()

	a.Router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var res respond.BaseResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !res.Success {
		t.Fatalf("expected success=true")
	}

	data, ok := res.Data.(map[string]any)
	if !ok {
		t.Fatalf("expected map data, got %T", res.Data)
	}
	modules, ok := data["modules"].([]any)
	if !ok || len(modules) == 0 || modules[0] != "health" {
		t.Fatalf("expected modules to include health, got %v", data["modules"])
	}
}

func TestHealthWithoutDBReturns503(t *testing.T) {
	a := setupTestApp()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	a.Router.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when DB is nil, got %d", rec.Code)
	}

	var res respond.BaseResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if res.Success {
		t.Fatalf("expected success=false")
	}
	if res.Error == nil || res.Error.Code != "SERVICE_UNAVAILABLE" {
		t.Fatalf("expected SERVICE_UNAVAILABLE error, got %+v", res.Error)
	}
}

func TestUnknownRouteReturnsJSON404(t *testing.T) {
	a := setupTestApp()
	req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
	rec := httptest.NewRecorder()

	a.Router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}

	ct := rec.Header().Get(echo.HeaderContentType)
	if !strings.Contains(ct, echo.MIMEApplicationJSON) {
		t.Fatalf("expected application/json content type, got %q", ct)
	}

	var res respond.BaseResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if res.Success || res.Error == nil || res.Error.Code != "NOT_FOUND" {
		t.Fatalf("expected NOT_FOUND error envelope, got %+v", res)
	}
}

func TestCORSPreflightAndAllowedOrigins(t *testing.T) {
	a := setupTestApp()

	req := httptest.NewRequest(http.MethodOptions, "/api/v1", nil)
	req.Header.Set(echo.HeaderOrigin, "http://localhost:3000")
	req.Header.Set(echo.HeaderAccessControlRequestMethod, http.MethodGet)
	rec := httptest.NewRecorder()

	a.Router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 for preflight, got %d", rec.Code)
	}
	if got := rec.Header().Get(echo.HeaderAccessControlAllowOrigin); got != "http://localhost:3000" {
		t.Fatalf("expected Allow-Origin http://localhost:3000, got %q", got)
	}
}

func TestRecoverJSONContentType(t *testing.T) {
	a := setupTestApp()
	a.Router.GET("/panic-test", func(c echo.Context) error {
		panic("boom")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic-test", nil)
	rec := httptest.NewRecorder()

	a.Router.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on panic, got %d", rec.Code)
	}
	ct := rec.Header().Get(echo.HeaderContentType)
	if !strings.Contains(ct, echo.MIMEApplicationJSON) {
		t.Fatalf("expected application/json content type, got %q", ct)
	}
}

func TestValidationErrorReturns400JSON(t *testing.T) {
	type sampleInput struct {
		Email string `json:"email" validate:"required,email"`
	}

	a := setupTestApp()
	a.Router.POST("/validate-test", func(c echo.Context) error {
		var req sampleInput
		if err := c.Bind(&req); err != nil {
			return err
		}
		if err := c.Validate(&req); err != nil {
			return err
		}
		return c.NoContent(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/validate-test", strings.NewReader(`{"email":"not-an-email"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	a.Router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for validation error, got %d", rec.Code)
	}

	var res respond.BaseResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if res.Success || res.Error == nil || res.Error.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected VALIDATION_ERROR envelope, got %+v", res)
	}
}

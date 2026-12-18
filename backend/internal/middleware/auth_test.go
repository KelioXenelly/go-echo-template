package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/config"

	"github.com/labstack/echo/v4"
)

type mockSessionStore struct {
	info *SessionInfo
	err  error
}

func (m *mockSessionStore) FindActiveSession(_ context.Context, _ string) (*SessionInfo, error) {
	return m.info, m.err
}

func TestGenerateAndHashSessionToken(t *testing.T) {
	raw1, hash1, err := GenerateSessionToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	raw2, hash2, err := GenerateSessionToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if raw1 == "" || raw1 == raw2 {
		t.Fatalf("expected unique non-empty tokens")
	}
	if hash1 != HashSessionToken(raw1) {
		t.Fatalf("hash mismatch")
	}
	if hash1 == hash2 || len(hash1) != 64 {
		t.Fatalf("expected unique 64-char sha256 hex digest")
	}
}

func TestSessionProtectedWithStore(t *testing.T) {
	config.Envs.SessionCookieName = "app_session"
	e := echo.New()

	t.Run("missing cookie returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		h := SessionProtectedWithStore(&mockSessionStore{})(func(c echo.Context) error {
			return c.NoContent(http.StatusOK)
		})

		if err := h(c); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("expired or unknown session returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.AddCookie(&http.Cookie{Name: "app_session", Value: "some-token"})
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		h := SessionProtectedWithStore(&mockSessionStore{err: sql.ErrNoRows})(func(c echo.Context) error {
			return c.NoContent(http.StatusOK)
		})

		if err := h(c); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("valid active session injects user_uuid and role", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.AddCookie(&http.Cookie{Name: "app_session", Value: "valid-token"})
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		store := &mockSessionStore{
			info: &SessionInfo{
				UserUUID: "usr-123",
				Role:     "ADMIN",
				IsActive: true,
			},
		}

		var gotUser, gotRole string
		h := SessionProtectedWithStore(store)(func(c echo.Context) error {
			gotUser = GetUserUUID(c)
			gotRole = GetRole(c)
			return c.NoContent(http.StatusOK)
		})

		if err := h(c); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		if gotUser != "usr-123" || gotRole != "ADMIN" {
			t.Fatalf("unexpected context values: user=%s role=%s", gotUser, gotRole)
		}
	})
}

func TestRequireRole(t *testing.T) {
	e := echo.New()

	t.Run("allowed role passes", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.Set(ContextKeyRole, "ADMIN")

		h := RequireRole("ADMIN", "STAFF")(func(c echo.Context) error {
			return c.NoContent(http.StatusOK)
		})
		_ = h(c)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("disallowed role returns 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.Set(ContextKeyRole, "USER")

		h := RequireRole("ADMIN")(func(c echo.Context) error {
			return c.NoContent(http.StatusOK)
		})
		_ = h(c)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", rec.Code)
		}
	})
}

package middleware

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"backend/internal/config"
	"backend/pkg/database"
	"backend/pkg/logger"
	"backend/pkg/respond"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

const (
	ContextKeyUserUUID = "user_uuid"
	ContextKeyRole     = "role"
)

// SessionStore abstracts session lookup so middleware is unit-testable and
// context-aware without leaking DB details into handlers.
type SessionStore interface {
	FindActiveSession(ctx context.Context, tokenHash string) (*SessionInfo, error)
}

type SessionInfo struct {
	UserUUID string `db:"user_uuid"`
	Role     string `db:"role"`
	IsActive bool   `db:"is_active"`
}

type dbSessionStore struct{}

func (s *dbSessionStore) FindActiveSession(ctx context.Context, tokenHash string) (*SessionInfo, error) {
	var info SessionInfo
	err := database.DB.GetContext(ctx, &info,
		`SELECT
			u.id AS user_uuid,
			u.role AS role,
			u.is_active AS is_active
		 FROM sessions s
		 INNER JOIN users u ON s.user_id = u.id
		 WHERE s.token_hash = $1
		   AND s.revoked_at IS NULL
		   AND s.expires_at > NOW()`,
		tokenHash,
	)
	if err != nil {
		return nil, err
	}
	return &info, nil
}

// SessionProtected validates the HttpOnly session cookie using a SHA-256 hash
// lookup against active, non-expired sessions in PostgreSQL.
func SessionProtected(next echo.HandlerFunc) echo.HandlerFunc {
	return SessionProtectedWithStore(&dbSessionStore{})(next)
}

// SessionProtectedWithStore allows injecting a mock SessionStore in unit tests.
func SessionProtectedWithStore(store SessionStore) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			cookieName := config.Envs.SessionCookieName
			if cookieName == "" {
				cookieName = "app_session"
			}

			cookie, err := c.Cookie(cookieName)
			if err != nil || cookie.Value == "" {
				return respond.Unauthorized(c, "Missing or invalid session")
			}

			tokenHash := HashSessionToken(cookie.Value)
			info, err := store.FindActiveSession(c.Request().Context(), tokenHash)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return respond.Unauthorized(c, "Session expired or invalid")
				}
				logger.Log.Error("middleware: session lookup failed", zap.Error(err))
				return respond.InternalError(c, "Internal server error during auth")
			}

			if !info.IsActive {
				return respond.Unauthorized(c, "Account has been deactivated")
			}

			c.Set(ContextKeyUserUUID, info.UserUUID)
			c.Set(ContextKeyRole, info.Role)

			return next(c)
		}
	}
}

// GenerateSessionToken creates a 32-byte cryptographically random opaque token
// and returns both the raw token (for the HttpOnly cookie) and its SHA-256 hex
// hash (for database storage).
func GenerateSessionToken() (rawToken string, tokenHash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	rawToken = base64.RawURLEncoding.EncodeToString(b)
	return rawToken, HashSessionToken(rawToken), nil
}

// HashSessionToken returns the lowercase hex SHA-256 digest of a raw token.
func HashSessionToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

// SetSessionCookie writes an HttpOnly, SameSite=Lax session cookie to the response.
func SetSessionCookie(c echo.Context, rawToken string, ttl time.Duration) {
	c.SetCookie(&http.Cookie{
		Name:     config.Envs.SessionCookieName,
		Value:    rawToken,
		Path:     "/",
		MaxAge:   int(ttl.Seconds()),
		HttpOnly: true,
		Secure:   config.Envs.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearSessionCookie expires the session cookie immediately on logout.
func ClearSessionCookie(c echo.Context) {
	c.SetCookie(&http.Cookie{
		Name:     config.Envs.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   config.Envs.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

// GetUserUUID extracts the authenticated user_uuid from Echo context.
func GetUserUUID(c echo.Context) string {
	v, _ := c.Get(ContextKeyUserUUID).(string)
	return v
}

// GetRole extracts the authenticated role name from Echo context.
func GetRole(c echo.Context) string {
	v, _ := c.Get(ContextKeyRole).(string)
	return v
}

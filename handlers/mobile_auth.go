package handlers

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/middleware"
)

const (
	// mobileAuthCodeTTL is the lifetime of the one-time handoff code created by
	// the OIDC callback and redeemed by POST /api/auth/mobile/exchange.
	mobileAuthCodeTTL = 2 * time.Minute
	// mobileAuthCallbackURL is the custom scheme registered by the Flutter app
	// in AndroidManifest.xml (dnd://auth).
	mobileAuthCallbackURL = "dnd://auth"
	// oidcMobileCookieMaxAge covers the whole browser round-trip (10 minutes).
	oidcMobileCookieMaxAge = 600
)

var (
	errMobileCodeInvalid  = errors.New("invalid mobile auth code")
	errMobileUserInactive = errors.New("inactive mobile auth user")
	// mobileAuthTableReady tracks which DB handles already have the table; the
	// migration creates it too, this guards unusual/manual DB setups.
	mobileAuthTableReady sync.Map // map[*sql.DB]struct{}
)

func ensureMobileAuthCodesTable() error {
	if _, ok := mobileAuthTableReady.Load(db.DB); ok {
		return nil
	}
	_, err := db.DB.Exec(`CREATE TABLE IF NOT EXISTS mobile_auth_codes (
		code_hash TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		created_at TEXT NOT NULL,
		expires_at TEXT NOT NULL,
		used_at TEXT
	)`)
	if err != nil {
		return err
	}
	mobileAuthTableReady.Store(db.DB, struct{}{})
	return nil
}

// isMobileOIDC reports whether the current browser flow was started by the
// mobile app. The flag is an HttpOnly cookie set by OIDCLogin on ?mobile=1 and
// cleared when the callback finishes (success or error).
func isMobileOIDC(c *gin.Context) bool {
	v, err := c.Cookie("oidc_mobile")
	return err == nil && v == "1"
}

func hashMobileAuthCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

// generateMobileAuthCode returns 32 random bytes encoded as unpadded base64url.
func generateMobileAuthCode() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// createMobileAuthCode issues a one-time code for userID. Only the SHA-256 hex
// hash is persisted; the raw code is returned once to the redirect URL.
func createMobileAuthCode(userID int64) (string, error) {
	if err := ensureMobileAuthCodesTable(); err != nil {
		return "", err
	}
	code, err := generateMobileAuthCode()
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	// Opportunistic cleanup; failure must not block a login.
	_, _ = db.DB.Exec(`DELETE FROM mobile_auth_codes WHERE expires_at < ?`, now.Format(time.RFC3339))
	_, err = db.DB.Exec(
		`INSERT INTO mobile_auth_codes (code_hash, user_id, created_at, expires_at, used_at) VALUES (?, ?, ?, ?, NULL)`,
		hashMobileAuthCode(code), userID, now.Format(time.RFC3339), now.Add(mobileAuthCodeTTL).Format(time.RFC3339),
	)
	if err != nil {
		return "", err
	}
	return code, nil
}

// consumeMobileAuthCode atomically marks a code as used and returns the current
// user row. The conditional UPDATE makes redemption single-use even if two
// exchange requests race.
func consumeMobileAuthCode(ctx context.Context, code string) (*oidcUser, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, errMobileCodeInvalid
	}
	if err := ensureMobileAuthCodesTable(); err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	hash := hashMobileAuthCode(code)
	res, err := db.DB.ExecContext(ctx,
		`UPDATE mobile_auth_codes SET used_at = ? WHERE code_hash = ? AND used_at IS NULL AND expires_at > ?`,
		now, hash, now,
	)
	if err != nil {
		return nil, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected != 1 {
		return nil, errMobileCodeInvalid
	}

	var userID int64
	if err := db.DB.QueryRowContext(ctx,
		`SELECT user_id FROM mobile_auth_codes WHERE code_hash = ?`, hash,
	).Scan(&userID); err != nil {
		return nil, errMobileCodeInvalid
	}
	u, err := scanOIDCUser(db.DB.QueryRowContext(ctx,
		`SELECT id, username, role, oidc_sub FROM users WHERE id = ?`, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errMobileUserInactive
	}
	if err != nil {
		return nil, err
	}
	// Account closure anonymises the user row with a "deleted-<id>" marker
	// instead of removing it; such an account must not receive a new session.
	if u.username == "" || u.username == fmt.Sprintf("deleted-%d", userID) {
		return nil, errMobileUserInactive
	}
	return u, nil
}

// MobileAuthExchange redeems a one-time OIDC handoff code for a normal session
// cookie and returns the cookie value in JSON for the Flutter client. It is
// intentionally unauthenticated: possession of the short-lived code is the
// proof that the browser OIDC login succeeded.
func MobileAuthExchange(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	var req struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Code) == "" {
		middleware.RecordAudit(c, middleware.AuditEntry{
			Action: "auth.mobile.exchange", AuthMethod: "oidc", Outcome: "failure",
			HTTPStatus: http.StatusBadRequest, Metadata: map[string]any{"provider": "oidc", "reason": "invalid_request"},
		})
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	u, err := consumeMobileAuthCode(c.Request.Context(), req.Code)
	if err != nil {
		status := http.StatusInternalServerError
		reason := "database_error"
		switch {
		case errors.Is(err, errMobileCodeInvalid):
			status, reason = http.StatusBadRequest, "invalid_code"
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid code"})
		case errors.Is(err, errMobileUserInactive):
			status, reason = http.StatusUnauthorized, "inactive_user"
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		}
		middleware.RecordAudit(c, middleware.AuditEntry{
			Action: "auth.mobile.exchange", AuthMethod: "oidc", Outcome: "failure",
			HTTPStatus: status, Metadata: map[string]any{"provider": "oidc", "reason": reason},
		})
		return
	}
	sessionID := middleware.Store.CreateWithAuth(u.id, u.username, u.role, c.ClientIP(), "oidc", u.oidcSub)
	middleware.SetSessionCookie(c, sessionID, middleware.SessionCookieMaxAge())
	middleware.RecordAudit(c, middleware.AuditEntry{
		Action: "auth.mobile.exchange", ActorID: formatInt64(u.id), ActorUsername: u.username,
		ActorRole: u.role, AuthMethod: "oidc", EntityType: "user", EntityID: formatInt64(u.id),
		Outcome: "success", HTTPStatus: http.StatusOK,
		Summary:  u.username + " exchanged mobile OIDC handoff code",
		Metadata: map[string]any{"provider": "oidc"},
	})
	c.JSON(http.StatusOK, gin.H{"session": sessionID})
}

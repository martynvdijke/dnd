package handlers

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/middleware"
)

const (
	// devicePairingTTL is how long the companion has to complete browser
	// approval before the pending request expires.
	devicePairingTTL = 600
	// devicePairingInterval is the minimum number of seconds between polls.
	devicePairingInterval = 2

	deviceUserCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	deviceUserCodeLen      = 6
	deviceApproveWindow    = 15 * time.Minute
	deviceApproveMaxFails  = 10
	deviceTerminalRetain   = 24 * 60 * 60
)

//go:embed templates/device.html
var deviceTemplatesFS embed.FS

var devicePageTemplate = template.Must(template.ParseFS(deviceTemplatesFS, "templates/device.html"))

// hashDeviceSecret returns the SHA-256 hex digest persisted for a device or
// user code; the plaintext secrets are never stored or logged.
func hashDeviceSecret(v string) string {
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}

// normalizeDeviceUserCode canonicalises the 6-character code shown on the
// pairing page: uppercase, with whitespace, dashes and underscores removed.
// It returns "" unless exactly six characters remain, all from the
// unambiguous alphabet (no I, O, 0 or 1).
func normalizeDeviceUserCode(raw string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(raw) {
		switch r {
		case ' ', '\t', '\n', '\r', '-', '_':
			continue
		}
		if !strings.ContainsRune(deviceUserCodeAlphabet, r) {
			return ""
		}
		b.WriteRune(r)
	}
	if b.Len() != deviceUserCodeLen {
		return ""
	}
	return b.String()
}

// formatDeviceUserCode groups the six characters for display only.
func formatDeviceUserCode(code string) string {
	if len(code) == deviceUserCodeLen {
		return code[:3] + "-" + code[3:]
	}
	return code
}

func generateDeviceUserCode() (string, error) {
	max := big.NewInt(int64(len(deviceUserCodeAlphabet)))
	var b strings.Builder
	for i := 0; i < deviceUserCodeLen; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b.WriteByte(deviceUserCodeAlphabet[n.Int64()])
	}
	return b.String(), nil
}

func generateDeviceCode() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func truncateDeviceText(s string, max int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) > max {
		return string(r[:max])
	}
	return s
}

// ─── Rate limiting ──────────────────────────────────────────────────────────

type deviceRateBucket struct {
	tokens float64
	last   time.Time
}

type deviceRateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*deviceRateBucket
	rate    float64
	burst   float64
}

func newDeviceRateLimiter(rate, burst float64) *deviceRateLimiter {
	return &deviceRateLimiter{buckets: map[string]*deviceRateBucket{}, rate: rate, burst: burst}
}

func (l *deviceRateLimiter) allow(key string) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if len(l.buckets) > 5000 {
		for k, v := range l.buckets {
			if now.Sub(v.last) > time.Hour {
				delete(l.buckets, k)
			}
		}
	}
	b, ok := l.buckets[key]
	if !ok {
		b = &deviceRateBucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	b.tokens += now.Sub(b.last).Seconds() * l.rate
	if b.tokens > l.burst {
		b.tokens = l.burst
	}
	b.last = now
	if b.tokens < 1 {
		wait := 1
		if l.rate > 0 {
			wait = int((1 - b.tokens) / l.rate)
			if wait < 1 {
				wait = 1
			}
		}
		return false, wait
	}
	b.tokens--
	return true, 0
}

func (l *deviceRateLimiter) reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buckets = map[string]*deviceRateBucket{}
}

var (
	// start: 10/hour per IP, burst 5/min; poll: 60/min per IP.
	deviceStartLimiter = newDeviceRateLimiter(10.0/3600.0, 5)
	devicePollLimiter  = newDeviceRateLimiter(60.0/60.0, 60)

	deviceApproveMu    sync.Mutex
	deviceApproveFails = map[string]deviceFailEntry{}
	devicePollMu       sync.Mutex
	deviceLastPolled   = map[string]time.Time{}
)

type deviceFailEntry struct {
	count   int
	resetAt time.Time
}

// ResetDeviceAuthForTest clears limiter and poll-throttle state between tests.
func ResetDeviceAuthForTest() {
	deviceStartLimiter.reset()
	devicePollLimiter.reset()
	deviceApproveMu.Lock()
	deviceApproveFails = map[string]deviceFailEntry{}
	deviceApproveMu.Unlock()
	devicePollMu.Lock()
	deviceLastPolled = map[string]time.Time{}
	devicePollMu.Unlock()
}

func deviceApproveBlocked(key string, now time.Time) (bool, int) {
	deviceApproveMu.Lock()
	defer deviceApproveMu.Unlock()
	e, ok := deviceApproveFails[key]
	if !ok || !now.Before(e.resetAt) {
		return false, 0
	}
	if e.count >= deviceApproveMaxFails {
		return true, int(e.resetAt.Sub(now).Seconds()) + 1
	}
	return false, 0
}

func deviceApproveFailure(key string, now time.Time) {
	deviceApproveMu.Lock()
	defer deviceApproveMu.Unlock()
	if len(deviceApproveFails) > 1000 {
		for k, e := range deviceApproveFails {
			if !now.Before(e.resetAt) {
				delete(deviceApproveFails, k)
			}
		}
	}
	e, ok := deviceApproveFails[key]
	if !ok || !now.Before(e.resetAt) {
		e = deviceFailEntry{resetAt: now.Add(deviceApproveWindow)}
	}
	e.count++
	deviceApproveFails[key] = e
}

func deviceApproveSuccess(key string) {
	deviceApproveMu.Lock()
	delete(deviceApproveFails, key)
	deviceApproveMu.Unlock()
}

// devicePollTooFast enforces the minimum poll interval per device code and
// records the current poll when allowed.
func devicePollTooFast(hash string, now time.Time) bool {
	devicePollMu.Lock()
	defer devicePollMu.Unlock()
	if len(deviceLastPolled) > 5000 {
		for k, t := range deviceLastPolled {
			if now.Sub(t) > 15*time.Minute {
				delete(deviceLastPolled, k)
			}
		}
	}
	if last, ok := deviceLastPolled[hash]; ok && now.Sub(last) < devicePairingInterval*time.Second {
		return true
	}
	deviceLastPolled[hash] = now
	return false
}

// ─── Persistence ────────────────────────────────────────────────────────────

type deviceAuthorizationRow struct {
	DeviceCodeHash string
	UserCodeHash   string
	DeviceName     string
	IP             string
	CreatedAt      int64
	ExpiresAt      int64
	UserID         sql.NullInt64
	ApprovedAt     sql.NullInt64
	DeniedAt       sql.NullInt64
	ConsumedAt     sql.NullInt64
}

const deviceRowColumns = `device_code_hash, user_code_hash, device_name, ip, created_at, expires_at, user_id, approved_at, denied_at, consumed_at`

func scanDeviceRow(row *sql.Row) (*deviceAuthorizationRow, error) {
	r := &deviceAuthorizationRow{}
	err := row.Scan(&r.DeviceCodeHash, &r.UserCodeHash, &r.DeviceName, &r.IP,
		&r.CreatedAt, &r.ExpiresAt, &r.UserID, &r.ApprovedAt, &r.DeniedAt, &r.ConsumedAt)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func loadDeviceByUserCodeHash(ctx context.Context, hash string) (*deviceAuthorizationRow, error) {
	return scanDeviceRow(db.DB.QueryRowContext(ctx,
		`SELECT `+deviceRowColumns+` FROM device_authorizations WHERE user_code_hash = ?`, hash))
}

func loadDeviceByDeviceCodeHash(ctx context.Context, hash string) (*deviceAuthorizationRow, error) {
	return scanDeviceRow(db.DB.QueryRowContext(ctx,
		`SELECT `+deviceRowColumns+` FROM device_authorizations WHERE device_code_hash = ?`, hash))
}

// cleanupDeviceAuthorizations removes expired pending rows and terminal rows
// that expired more than 24 hours ago so recent outcomes remain inspectable.
func cleanupDeviceAuthorizations(now int64) {
	_, _ = db.DB.Exec(`DELETE FROM device_authorizations
		WHERE (approved_at IS NULL AND denied_at IS NULL AND consumed_at IS NULL AND expires_at <= ?)
		   OR expires_at <= ?`, now, now-deviceTerminalRetain)
}

// ─── Users and sessions ─────────────────────────────────────────────────────

type deviceUser struct {
	ID          int64
	Username    string
	DisplayName string
	Email       string
	Role        string
}

func (u *deviceUser) active() bool {
	return u.Username != "" && u.Username != fmt.Sprintf("deleted-%d", u.ID)
}

func (u *deviceUser) name() string {
	if n := strings.TrimSpace(u.DisplayName); n != "" {
		return n
	}
	return u.Username
}

func loadDeviceUser(ctx context.Context, userID int64) (*deviceUser, error) {
	u := &deviceUser{}
	err := db.DB.QueryRowContext(ctx,
		`SELECT id, username, COALESCE(display_name, ''), COALESCE(email, ''), role FROM users WHERE id = ?`,
		userID).Scan(&u.ID, &u.Username, &u.DisplayName, &u.Email, &u.Role)
	if err != nil {
		return nil, err
	}
	if !u.active() {
		return nil, sql.ErrNoRows
	}
	return u, nil
}

// deviceSession validates the browser session cookie with the same password
// cutover rule as middleware.AuthRequired. It returns the session id and user.
func deviceSession(c *gin.Context) (string, *deviceUser, bool) {
	sid, err := c.Cookie("session")
	if err != nil || sid == "" {
		return "", nil, false
	}
	sess := middleware.Store.Get(sid)
	if sess == nil {
		return "", nil, false
	}
	if sess.AuthMethod == "password" && !middleware.PasswordFallbackEnabled() {
		middleware.Store.Delete(sid)
		return "", nil, false
	}
	u, err := loadDeviceUser(c.Request.Context(), sess.UserID)
	if err != nil {
		return "", nil, false
	}
	return sid, u, true
}

func validDeviceCSRF(sid string, c *gin.Context) bool {
	expected := middleware.CSRFHash(sid)
	token := c.PostForm("csrf_token")
	if token == "" {
		token = c.GetHeader("X-CSRF-Token")
	}
	if token == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(token), []byte(expected)) == 1
}

// ─── JSON endpoints ─────────────────────────────────────────────────────────

type deviceStartResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

func deviceClientIP(c *gin.Context) string {
	return truncateDeviceText(c.ClientIP(), 100)
}

func deviceJSONError(c *gin.Context, code, description string, retryAfter int) {
	if retryAfter > 0 {
		c.Header("Retry-After", strconv.Itoa(retryAfter))
	}
	body := gin.H{"error": code}
	if description != "" {
		body["error_description"] = description
	}
	c.JSON(http.StatusBadRequest, body)
}

// DeviceAuthStart begins a device pairing request. It is public and returns
// the high-entropy device code exactly once; only its hash is persisted.
func DeviceAuthStart(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	ip := deviceClientIP(c)
	if allowed, wait := deviceStartLimiter.allow("start:" + ip); !allowed {
		auditDeviceEvent(c, nil, "auth.device.start", "denied", "", http.StatusTooManyRequests, map[string]any{"reason": "rate_limited"})
		c.Header("Retry-After", strconv.Itoa(wait))
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "rate_limited", "error_description": "Too many pairing requests. Try again later."})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<16)
	var req struct {
		DeviceName string `json:"device_name"`
	}
	_ = c.ShouldBindJSON(&req)
	deviceName := truncateDeviceText(req.DeviceName, 200)
	if deviceName == "" {
		deviceName = truncateDeviceText(c.Request.UserAgent(), 200)
	}
	if deviceName == "" {
		deviceName = truncateDeviceText(c.Request.Host, 200)
	}
	if deviceName == "" {
		deviceName = "Unknown device"
	}

	now := time.Now().Unix()
	cleanupDeviceAuthorizations(now)

	deviceCode, err := generateDeviceCode()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server_error"})
		return
	}
	deviceCodeHash := hashDeviceSecret(deviceCode)

	var userCode string
	created := false
	for attempt := 0; attempt < 3; attempt++ {
		userCode, err = generateDeviceUserCode()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "server_error"})
			return
		}
		_, err = db.DB.Exec(
			`INSERT INTO device_authorizations(device_code_hash, user_code_hash, device_name, ip, created_at, expires_at)
			 VALUES(?, ?, ?, ?, ?, ?)`,
			deviceCodeHash, hashDeviceSecret(userCode), deviceName, ip, now, now+devicePairingTTL)
		if err == nil {
			created = true
			break
		}
	}
	if !created {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server_error"})
		return
	}

	verificationURI := strings.TrimRight(publicBaseURL(c), "/") + "/auth/device"
	auditDeviceEvent(c, nil, "auth.device.start", "success", "started device pairing for "+deviceName,
		http.StatusOK, map[string]any{"device_name": deviceName})
	c.JSON(http.StatusOK, deviceStartResponse{
		DeviceCode:              deviceCode,
		UserCode:                userCode,
		VerificationURI:         verificationURI,
		VerificationURIComplete: verificationURI + "?code=" + url.QueryEscape(userCode),
		ExpiresIn:               devicePairingTTL,
		Interval:                devicePairingInterval,
	})
}

// DeviceAuthPoll checks a device code and, once approved, consumes it
// atomically and creates a normal session for the device.
func DeviceAuthPoll(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	ip := deviceClientIP(c)
	if allowed, wait := devicePollLimiter.allow("poll:" + ip); !allowed {
		c.Header("Retry-After", strconv.Itoa(wait))
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "rate_limited", "error_description": "Too many poll requests. Slow down."})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<16)
	var req struct {
		DeviceCode string `json:"device_code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.DeviceCode) == "" {
		deviceJSONError(c, "invalid_grant", "The device code is invalid.", 0)
		return
	}
	rawDeviceCode := strings.TrimSpace(req.DeviceCode)
	hash := hashDeviceSecret(rawDeviceCode)
	ctx := c.Request.Context()
	nowTime := time.Now()
	now := nowTime.Unix()

	row, err := loadDeviceByDeviceCodeHash(ctx, hash)
	if errors.Is(err, sql.ErrNoRows) {
		cleanupDeviceAuthorizations(now)
		deviceJSONError(c, "invalid_grant", "The device code is invalid or was already used.", 0)
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server_error"})
		return
	}
	if row.ConsumedAt.Valid {
		deviceJSONError(c, "invalid_grant", "The device code is invalid or was already used.", 0)
		return
	}
	if row.ExpiresAt <= now {
		_, _ = db.DB.Exec(`DELETE FROM device_authorizations WHERE device_code_hash = ?`, hash)
		cleanupDeviceAuthorizations(now)
		deviceJSONError(c, "expired_token", "The pairing request has expired. Start again.", 0)
		return
	}
	if row.DeniedAt.Valid {
		auditDeviceEvent(c, nil, "auth.device.poll", "denied", "device pairing request was denied",
			http.StatusBadRequest, map[string]any{"reason": "access_denied", "device_name": row.DeviceName})
		cleanupDeviceAuthorizations(now)
		deviceJSONError(c, "access_denied", "The pairing request was denied.", 0)
		return
	}
	if row.UserID.Valid && row.ApprovedAt.Valid {
		user, err := loadDeviceUser(ctx, row.UserID.Int64)
		if err != nil {
			cleanupDeviceAuthorizations(now)
			if errors.Is(err, sql.ErrNoRows) {
				deviceJSONError(c, "access_denied", "The approving account is no longer available.", 0)
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "server_error"})
			}
			return
		}
		res, err := db.DB.ExecContext(ctx,
			`UPDATE device_authorizations SET consumed_at = ?
			 WHERE device_code_hash = ? AND user_id IS NOT NULL AND approved_at IS NOT NULL
			   AND denied_at IS NULL AND consumed_at IS NULL AND expires_at > ?`,
			now, hash, now)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "server_error"})
			return
		}
		affected, err := res.RowsAffected()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "server_error"})
			return
		}
		if affected != 1 {
			// Lost the race or the row changed under us: report its state.
			fresh, ferr := loadDeviceByDeviceCodeHash(ctx, hash)
			if ferr != nil || fresh.ConsumedAt.Valid || fresh.UserID.Int64 != user.ID {
				deviceJSONError(c, "invalid_grant", "The device code is invalid or was already used.", 0)
				return
			}
			if fresh.ExpiresAt <= now {
				deviceJSONError(c, "expired_token", "The pairing request has expired. Start again.", 0)
				return
			}
			if fresh.DeniedAt.Valid {
				deviceJSONError(c, "access_denied", "The pairing request was denied.", 0)
				return
			}
			deviceJSONError(c, "invalid_grant", "The device code is invalid or was already used.", 0)
			return
		}
		cleanupDeviceAuthorizations(now)
		sessionID := middleware.Store.CreateWithAuth(user.ID, user.Username, user.Role, ip, "device", "")
		middleware.SetSessionCookie(c, sessionID, middleware.SessionCookieMaxAge())
		auditDeviceEvent(c, user,
			"auth.device.poll", "success", user.Username+" signed in from paired device",
			http.StatusOK, map[string]any{"device_name": row.DeviceName, "device_auth": true})
		c.JSON(http.StatusOK, gin.H{
			"session":     sessionID,
			"token":       sessionID,
			"token_type":  "Cookie",
			"cookie_name": "session",
			"csrf":        middleware.CSRFHash(sessionID),
			"expires_in":  int(middleware.SessionTTL() / time.Second),
			"user": gin.H{
				"id":       user.ID,
				"name":     user.name(),
				"username": user.Username,
				"email":    user.Email,
				"role":     user.Role,
			},
		})
		return
	}

	// Still waiting for the user to approve or deny in the browser.
	if devicePollTooFast(hash, nowTime) {
		cleanupDeviceAuthorizations(now)
		deviceJSONError(c, "slow_down", "Polling too quickly. Wait before the next poll.", 5)
		return
	}
	cleanupDeviceAuthorizations(now)
	deviceJSONError(c, "authorization_pending", "The user has not approved this sign-in yet.", devicePairingInterval)
}

// ─── Approval page ──────────────────────────────────────────────────────────

type devicePageData struct {
	State        string
	Code         string
	CodeDisplay  string
	DeviceName   string
	IP           string
	CreatedAt    string
	ExpiresAt    string
	Message      string
	SignedInName string
	Email        string
	CSRF         string
}

func formatDeviceUnix(v int64) string {
	if v <= 0 {
		return ""
	}
	return time.Unix(v, 0).UTC().Format("2006-01-02 15:04 UTC")
}

func renderDevicePage(c *gin.Context, status int, data devicePageData) {
	c.Header("Cache-Control", "no-store")
	var buf bytes.Buffer
	if err := devicePageTemplate.Execute(&buf, data); err != nil {
		InternalErrorText(c, err)
		return
	}
	c.Data(status, "text/html; charset=utf-8", buf.Bytes())
}

func newDevicePageData(sid string, u *deviceUser) devicePageData {
	data := devicePageData{CSRF: middleware.CSRFHash(sid)}
	if u != nil {
		data.SignedInName = u.name()
		data.Email = u.Email
	}
	return data
}

// DeviceApprovalPage is the browser half of the pairing flow. It requires an
// existing signed-in session and supports manual entry of the 6-character code.
func DeviceApprovalPage(c *gin.Context) {
	sid, u, ok := deviceSession(c)
	if !ok {
		c.Redirect(http.StatusSeeOther, "/login?next="+url.QueryEscape(c.Request.URL.RequestURI()))
		return
	}
	now := time.Now().Unix()
	rawCode := strings.TrimSpace(c.Query("code"))
	statusParam := strings.TrimSpace(c.Query("status"))
	view := newDevicePageData(sid, u)
	view.Code = rawCode

	if rawCode == "" {
		switch statusParam {
		case "approved":
			view.State = "approved"
			view.Message = "You're signed in. Return to the Villum app; you can close this tab."
		case "denied":
			view.State = "denied"
			view.Message = "This sign-in request was cancelled. Nothing was approved."
		default:
			view.State = "entry"
		}
		renderDevicePage(c, http.StatusOK, view)
		return
	}

	code := normalizeDeviceUserCode(rawCode)
	if code == "" {
		view.State = "invalid"
		view.Message = "That sign-in code is not valid. Enter the 6-character code shown on your device."
		renderDevicePage(c, http.StatusBadRequest, view)
		return
	}
	view.Code = code
	view.CodeDisplay = formatDeviceUserCode(code)
	row, err := loadDeviceByUserCodeHash(c.Request.Context(), hashDeviceSecret(code))
	if errors.Is(err, sql.ErrNoRows) {
		view.State = "invalid"
		view.Message = "That sign-in code is not valid. Enter the 6-character code shown on your device."
		renderDevicePage(c, http.StatusBadRequest, view)
		return
	}
	if err != nil {
		InternalErrorText(c, err)
		return
	}
	view.DeviceName = row.DeviceName
	view.IP = row.IP
	view.CreatedAt = formatDeviceUnix(row.CreatedAt)
	view.ExpiresAt = formatDeviceUnix(row.ExpiresAt)

	switch {
	case row.DeniedAt.Valid:
		view.State = "denied"
		view.Message = "This sign-in request was cancelled. Nothing was approved."
	case row.ApprovedAt.Valid:
		view.State = "approved"
		view.Message = "You're signed in. Return to the Villum app; you can close this tab."
	case row.ExpiresAt <= now:
		view.State = "expired"
		view.Message = "This sign-in request has expired. Start again from the Villum app."
		renderDevicePage(c, http.StatusBadRequest, view)
		return
	default:
		view.State = "pending"
		view.Message = "Only approve if you started this sign-in from your own device."
	}
	renderDevicePage(c, http.StatusOK, view)
}

// DeviceApprove binds a pending request to the signed-in user. Approving an
// already-approved request for the same user is idempotent.
func DeviceApprove(c *gin.Context) {
	sid, u, ok := deviceSession(c)
	if !ok {
		c.String(http.StatusUnauthorized, "Sign in required to approve a device.")
		return
	}
	if !validDeviceCSRF(sid, c) {
		c.String(http.StatusForbidden, "Invalid or missing CSRF token.")
		return
	}
	nowTime := time.Now()
	now := nowTime.Unix()
	key := fmt.Sprintf("%d:%s", u.ID, deviceClientIP(c))
	if blocked, retry := deviceApproveBlocked(key, nowTime); blocked {
		data := newDevicePageData(sid, u)
		data.State = "pending"
		data.Code = strings.TrimSpace(c.PostForm("code"))
		data.Message = "Too many failed approval attempts. Try again later."
		c.Header("Retry-After", strconv.Itoa(retry))
		renderDevicePage(c, http.StatusTooManyRequests, data)
		return
	}
	rawCode := strings.TrimSpace(c.PostForm("code"))
	view := newDevicePageData(sid, u)
	view.Code = rawCode
	code := normalizeDeviceUserCode(rawCode)
	if code == "" {
		deviceApproveFailure(key, nowTime)
		view.State = "invalid"
		view.Message = "That sign-in code is not valid. Enter the 6-character code shown on your device."
		renderDevicePage(c, http.StatusBadRequest, view)
		return
	}
	view.Code = code
	view.CodeDisplay = formatDeviceUserCode(code)
	codeHash := hashDeviceSecret(code)

	res, err := db.DB.ExecContext(c.Request.Context(),
		`UPDATE device_authorizations SET user_id = ?, approved_at = ?
		 WHERE user_code_hash = ? AND user_id IS NULL AND approved_at IS NULL
		   AND denied_at IS NULL AND consumed_at IS NULL AND expires_at > ?`,
		u.ID, now, codeHash, now)
	if err != nil {
		InternalErrorText(c, err)
		return
	}
	affected, err := res.RowsAffected()
	if err != nil {
		InternalErrorText(c, err)
		return
	}
	if affected == 1 {
		deviceApproveSuccess(key)
		auditDeviceEvent(c, u, "auth.device.approve", "success", u.Username+" approved a device sign-in",
			http.StatusSeeOther, map[string]any{"device_name": "pending"})
		c.Redirect(http.StatusSeeOther, "/auth/device?code="+url.QueryEscape(code)+"&status=approved")
		return
	}

	row, err := loadDeviceByUserCodeHash(c.Request.Context(), codeHash)
	if errors.Is(err, sql.ErrNoRows) {
		deviceApproveFailure(key, nowTime)
		view.State = "invalid"
		view.Message = "That sign-in code is not valid. Enter the 6-character code shown on your device."
		renderDevicePage(c, http.StatusBadRequest, view)
		return
	}
	if err != nil {
		InternalErrorText(c, err)
		return
	}
	view.DeviceName = row.DeviceName
	view.IP = row.IP
	view.CreatedAt = formatDeviceUnix(row.CreatedAt)
	view.ExpiresAt = formatDeviceUnix(row.ExpiresAt)
	switch {
	case row.ExpiresAt <= now:
		deviceApproveFailure(key, nowTime)
		view.State = "expired"
		view.Message = "This sign-in request has expired. Start again from the Villum app."
		renderDevicePage(c, http.StatusBadRequest, view)
	case row.DeniedAt.Valid:
		deviceApproveFailure(key, nowTime)
		view.State = "denied"
		view.Message = "This sign-in request was already cancelled."
		renderDevicePage(c, http.StatusBadRequest, view)
	case row.UserID.Valid && row.UserID.Int64 == u.ID && row.ApprovedAt.Valid:
		deviceApproveSuccess(key)
		auditDeviceEvent(c, u, "auth.device.approve", "success", u.Username+" re-approved their device sign-in",
			http.StatusSeeOther, map[string]any{"device_name": row.DeviceName})
		c.Redirect(http.StatusSeeOther, "/auth/device?code="+url.QueryEscape(code)+"&status=approved")
	default:
		deviceApproveFailure(key, nowTime)
		view.State = "invalid"
		view.Message = "This sign-in request is no longer valid. It may have expired, been cancelled, or already been approved by another account."
		renderDevicePage(c, http.StatusBadRequest, view)
	}
}

// DeviceDeny marks a pending request as denied so the companion poll stops
// with access_denied.
func DeviceDeny(c *gin.Context) {
	sid, u, ok := deviceSession(c)
	if !ok {
		c.String(http.StatusUnauthorized, "Sign in required to cancel a device request.")
		return
	}
	if !validDeviceCSRF(sid, c) {
		c.String(http.StatusForbidden, "Invalid or missing CSRF token.")
		return
	}
	code := normalizeDeviceUserCode(c.PostForm("code"))
	if code == "" {
		c.Redirect(http.StatusSeeOther, "/auth/device?status=denied")
		return
	}
	now := time.Now().Unix()
	codeHash := hashDeviceSecret(code)
	res, err := db.DB.ExecContext(c.Request.Context(),
		`UPDATE device_authorizations SET denied_at = ?
		 WHERE user_code_hash = ? AND approved_at IS NULL AND consumed_at IS NULL
		   AND denied_at IS NULL AND expires_at > ?`,
		now, codeHash, now)
	if err != nil {
		InternalErrorText(c, err)
		return
	}
	if affected, _ := res.RowsAffected(); affected == 1 {
		auditDeviceEvent(c, u, "auth.device.deny", "success", "denied a device sign-in request",
			http.StatusSeeOther, map[string]any{"device_name": "pending"})
		c.Redirect(http.StatusSeeOther, "/auth/device?code="+url.QueryEscape(code)+"&status=denied")
		return
	}
	row, err := loadDeviceByUserCodeHash(c.Request.Context(), codeHash)
	if err == nil && row.DeniedAt.Valid {
		c.Redirect(http.StatusSeeOther, "/auth/device?code="+url.QueryEscape(code)+"&status=denied")
		return
	}
	c.Redirect(http.StatusSeeOther, "/auth/device?code="+url.QueryEscape(code))
}

// auditDeviceEvent records a device-pairing auth event. u is the signed-in
// browser user when available (approve/deny/poll success); nil for the public
// device start/deny-poll paths. Device and user codes are never included.
func auditDeviceEvent(c *gin.Context, u *deviceUser, action, outcome, summary string, status int, meta map[string]any) {
	entry := middleware.AuditEntry{
		Action:     action,
		EntityType: "device",
		Outcome:    outcome,
		HTTPStatus: status,
		Summary:    summary,
		Metadata:   meta,
	}
	if u != nil {
		entry.ActorID = formatInt64(u.ID)
		entry.ActorUsername = u.Username
		entry.ActorRole = u.Role
		if u.Role == "admin" {
			entry.ActorType = "admin"
		} else {
			entry.ActorType = "user"
		}
		if entry.AuthMethod == "" {
			entry.AuthMethod = "session"
		}
	} else {
		entry.ActorType = "anonymous"
		entry.AuthMethod = "device"
	}
	middleware.RecordAudit(c, entry)
}

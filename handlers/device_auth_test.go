package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/handlers/testutil"
	"villum/middleware"
)

func deviceTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	testutil.NewDB(t)
	t.Cleanup(func() { testutil.CloseDB(t) })
	oldStore := middleware.Store
	middleware.Store = middleware.NewDBSessionStore(db.DB)
	t.Cleanup(func() { middleware.Store = oldStore })
	ResetDeviceAuthForTest()
	t.Cleanup(ResetDeviceAuthForTest)

	r := gin.New()
	r.POST("/auth/device/start", DeviceAuthStart)
	r.POST("/auth/device/poll", DeviceAuthPoll)
	r.GET("/auth/device", DeviceApprovalPage)
	r.POST("/auth/device/approve", DeviceApprove)
	r.POST("/auth/device/deny", DeviceDeny)
	r.GET("/api/user/me", middleware.AuthRequired(), GetMe)
	return r
}

func deviceTestUser(t *testing.T, username, role string) *deviceUser {
	t.Helper()
	u, err := db.Client.User.Create().
		SetUsername(username).
		SetPassword("hash").
		SetDisplayName(strings.ToUpper(username[:1]) + username[1:]).
		SetEmail(username + "@example.com").
		SetRole(role).
		Save(context.Background())
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return &deviceUser{ID: u.ID, Username: u.Username, DisplayName: u.DisplayName, Email: u.Email, Role: u.Role}
}

func deviceTestSession(t *testing.T, u *deviceUser, method string) string {
	t.Helper()
	return middleware.Store.CreateWithAuth(u.ID, u.Username, u.Role, "127.0.0.1", method, "")
}

func postDeviceStart(t *testing.T, r *gin.Engine, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/device/start", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func postDevicePoll(t *testing.T, r *gin.Engine, deviceCode string) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"device_code": deviceCode})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/device/poll", strings.NewReader(string(b)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func decodeDeviceJSON(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode json: %v body=%s", err, w.Body.String())
	}
	return m
}

func startDevice(t *testing.T, r *gin.Engine) (deviceCode, userCode string) {
	t.Helper()
	w := postDeviceStart(t, r, `{"device_name":"Living Room TV"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("start status %d: %s", w.Code, w.Body.String())
	}
	m := decodeDeviceJSON(t, w)
	deviceCode, _ = m["device_code"].(string)
	userCode, _ = m["user_code"].(string)
	if deviceCode == "" || userCode == "" {
		t.Fatalf("start response missing codes: %v", m)
	}
	return deviceCode, userCode
}

func postDeviceForm(t *testing.T, r *gin.Engine, path, sid string, form map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	vals := url.Values{}
	for k, v := range form {
		vals.Set(k, v)
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(vals.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if sid != "" {
		req.AddCookie(&http.Cookie{Name: "session", Value: sid})
	}
	r.ServeHTTP(w, req)
	return w
}

func getDevicePage(t *testing.T, r *gin.Engine, sid, query string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/auth/device"+query, nil)
	if sid != "" {
		req.AddCookie(&http.Cookie{Name: "session", Value: sid})
	}
	r.ServeHTTP(w, req)
	return w
}

func TestDeviceUserCodeNormalizationAndAlphabet(t *testing.T) {
	cases := map[string]string{
		"K7M4QX":    "K7M4QX",
		"k7m4qx":    "K7M4QX",
		" k7m-4qx ": "K7M4QX",
		"K7M_4Q X":  "K7M4QX",
		"K7M4Q":     "",
		"K7M4QXX":   "",
		"K7M4QI":    "",
		"K7M4QO":    "",
		"K7M4Q0":    "",
		"K7M4Q1":    "",
		"K7M4Q!":    "",
	}
	for raw, want := range cases {
		if got := normalizeDeviceUserCode(raw); got != want {
			t.Errorf("normalizeDeviceUserCode(%q) = %q, want %q", raw, got, want)
		}
	}
	if got := formatDeviceUserCode("K7M4QX"); got != "K7M-4QX" {
		t.Fatalf("formatDeviceUserCode = %q", got)
	}
	for i := 0; i < 50; i++ {
		code, err := generateDeviceUserCode()
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		if len(code) != 6 || normalizeDeviceUserCode(code) != code {
			t.Fatalf("generated code %q not 6 unambiguous chars", code)
		}
		// Unambiguous alphabet must not include lookalikes.
		if strings.ContainsAny(code, "IO01") {
			t.Fatalf("generated code %q contains ambiguous char", code)
		}
	}
}

func TestDeviceStartStoresHashesAndPollThrottle(t *testing.T) {
	r := deviceTestRouter(t)
	w := postDeviceStart(t, r, `{"device_name":"Living Room TV"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("start status %d: %s", w.Code, w.Body.String())
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("Cache-Control = %q", cc)
	}
	m := decodeDeviceJSON(t, w)
	deviceCode := m["device_code"].(string)
	userCode := m["user_code"].(string)
	if len(userCode) != 6 {
		t.Fatalf("user_code %q not 6 chars", userCode)
	}
	if m["expires_in"].(float64) != 600 || m["interval"].(float64) != 2 {
		t.Fatalf("unexpected ttl/interval: %v", m)
	}
	if !strings.HasSuffix(m["verification_uri"].(string), "/auth/device") {
		t.Fatalf("verification_uri = %v", m["verification_uri"])
	}
	if m["verification_uri_complete"] != m["verification_uri"].(string)+"?code="+userCode {
		t.Fatalf("verification_uri_complete = %v", m["verification_uri_complete"])
	}

	var deviceHash, userHash, deviceName string
	var createdAt, expiresAt int64
	if err := db.DB.QueryRow(`SELECT device_code_hash, user_code_hash, device_name, created_at, expires_at FROM device_authorizations`).
		Scan(&deviceHash, &userHash, &deviceName, &createdAt, &expiresAt); err != nil {
		t.Fatalf("query row: %v", err)
	}
	sum := sha256.Sum256([]byte(deviceCode))
	if deviceHash != hex.EncodeToString(sum[:]) || deviceHash == deviceCode {
		t.Fatalf("device code not stored as sha256: %q", deviceHash)
	}
	sum = sha256.Sum256([]byte(userCode))
	if userHash != hex.EncodeToString(sum[:]) || userHash == userCode {
		t.Fatalf("user code not stored as sha256: %q", userHash)
	}
	if deviceName != "Living Room TV" {
		t.Fatalf("device_name = %q", deviceName)
	}
	if expiresAt-createdAt != 600 {
		t.Fatalf("ttl = %d", expiresAt-createdAt)
	}

	// First poll is pending with Retry-After 2.
	w = postDevicePoll(t, r, deviceCode)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("pending poll status %d: %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Retry-After"); got != "2" {
		t.Fatalf("pending Retry-After = %q", got)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("poll Cache-Control = %q", got)
	}
	if errCode := decodeDeviceJSON(t, w)["error"]; errCode != "authorization_pending" {
		t.Fatalf("pending error = %v", errCode)
	}

	// Polling again immediately triggers slow_down with Retry-After 5.
	w = postDevicePoll(t, r, deviceCode)
	if got := w.Header().Get("Retry-After"); got != "5" {
		t.Fatalf("slow_down Retry-After = %q", got)
	}
	if errCode := decodeDeviceJSON(t, w)["error"]; errCode != "slow_down" {
		t.Fatalf("slow_down error = %v", errCode)
	}

	// After the interval passes, polling is pending again.
	devicePollMu.Lock()
	deviceLastPolled[hashDeviceSecret(deviceCode)] = time.Now().Add(-3 * time.Second)
	devicePollMu.Unlock()
	w = postDevicePoll(t, r, deviceCode)
	if errCode := decodeDeviceJSON(t, w)["error"]; errCode != "authorization_pending" {
		t.Fatalf("pending after wait error = %v", errCode)
	}
}

func TestDeviceApproveFlowSingleUseSession(t *testing.T) {
	r := deviceTestRouter(t)
	deviceCode, userCode := startDevice(t, r)
	u := deviceTestUser(t, "alice", "dm")
	sid := deviceTestSession(t, u, "oidc")
	csrf := middleware.CSRFHash(sid)

	// Approval page with code shows device details and CSRF-protected forms.
	w := getDevicePage(t, r, sid, "?code="+url.QueryEscape(userCode))
	if w.Code != http.StatusOK {
		t.Fatalf("approval page status %d: %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	for _, want := range []string{
		"Living Room TV", "Approve this sign-in", `name="csrf_token" value="` + csrf + `"`,
		`action="/auth/device/approve"`, `action="/auth/device/deny"`, `name="code"`,
		`maxlength="9"`, `autocomplete="off"`, `placeholder="ABC123"`, `value="` + userCode + `"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("approval page missing %q", want)
		}
	}

	// Missing auth and bad CSRF are refused.
	if w := postDeviceForm(t, r, "/auth/device/approve", "", map[string]string{"code": userCode, "csrf_token": csrf}); w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated approve status %d", w.Code)
	}
	if w := postDeviceForm(t, r, "/auth/device/approve", sid, map[string]string{"code": userCode, "csrf_token": "wrong"}); w.Code != http.StatusForbidden {
		t.Fatalf("bad CSRF approve status %d", w.Code)
	}

	// Normalize lower-case/dashed code on approval.
	grouped := strings.ToLower(userCode[:3] + "-" + userCode[3:])
	w = postDeviceForm(t, r, "/auth/device/approve", sid, map[string]string{"code": grouped, "csrf_token": csrf})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("approve status %d: %s", w.Code, w.Body.String())
	}
	if loc := w.Header().Get("Location"); loc != "/auth/device?code="+userCode+"&status=approved" {
		t.Fatalf("approve redirect = %q", loc)
	}
	// Idempotent repeat by same user.
	if w := postDeviceForm(t, r, "/auth/device/approve", sid, map[string]string{"code": userCode, "csrf_token": csrf}); w.Code != http.StatusSeeOther {
		t.Fatalf("repeat approve status %d: %s", w.Code, w.Body.String())
	}
	if w := getDevicePage(t, r, sid, "?code="+userCode); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "signed in") {
		t.Fatalf("approved page = %d %s", w.Code, w.Body.String())
	}

	// Poll consumes the approval atomically and returns the normal session.
	poll := postDevicePoll(t, r, deviceCode)
	if poll.Code != http.StatusOK {
		t.Fatalf("approved poll status %d: %s", poll.Code, poll.Body.String())
	}
	if got := poll.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("poll Cache-Control = %q", got)
	}
	pm := decodeDeviceJSON(t, poll)
	session, _ := pm["session"].(string)
	if session == "" || pm["token"] != session {
		t.Fatalf("poll missing session/token: %v", pm)
	}
	if pm["token_type"] != "Cookie" || pm["cookie_name"] != "session" {
		t.Fatalf("poll token metadata: %v", pm)
	}
	if pm["csrf"] != csrfForSession(session) {
		t.Fatalf("poll csrf mismatch: %v", pm["csrf"])
	}
	userMap, _ := pm["user"].(map[string]any)
	if userMap["id"].(float64) != float64(u.ID) || userMap["username"] != "alice" ||
		userMap["email"] != "alice@example.com" || userMap["role"] != "dm" || userMap["name"] != "Alice" {
		t.Fatalf("poll user = %v", userMap)
	}

	var authMethod string
	var sessUserID int64
	if err := db.DB.QueryRow(`SELECT user_id, auth_method FROM auth_sessions WHERE id = ?`, session).Scan(&sessUserID, &authMethod); err != nil {
		t.Fatalf("session row: %v", err)
	}
	if sessUserID != u.ID || authMethod != "device" {
		t.Fatalf("session row user=%d method=%q", sessUserID, authMethod)
	}

	// The returned session authenticates normal API requests.
	w = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/user/me", nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: session})
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("session not accepted: %d %s", w.Code, w.Body.String())
	}
	if me := decodeDeviceJSON(t, w); me["username"] != "alice" || me["role"] != "dm" {
		t.Fatalf("me = %v", me)
	}

	// Second poll is rejected: consumed code is single-use.
	w = postDevicePoll(t, r, deviceCode)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("second poll status %d: %s", w.Code, w.Body.String())
	}
	if errCode := decodeDeviceJSON(t, w)["error"]; errCode != "invalid_grant" {
		t.Fatalf("second poll error = %v", errCode)
	}
}

func csrfForSession(session string) string {
	return middleware.CSRFHash(session)
}

func TestDeviceApproveByAnotherUserRejected(t *testing.T) {
	r := deviceTestRouter(t)
	_, userCode := startDevice(t, r)
	first := deviceTestUser(t, "first", "user")
	second := deviceTestUser(t, "second", "user")
	sid1 := deviceTestSession(t, first, "oidc")
	sid2 := deviceTestSession(t, second, "oidc")

	if w := postDeviceForm(t, r, "/auth/device/approve", sid1, map[string]string{"code": userCode, "csrf_token": middleware.CSRFHash(sid1)}); w.Code != http.StatusSeeOther {
		t.Fatalf("first approve status %d", w.Code)
	}
	w := postDeviceForm(t, r, "/auth/device/approve", sid2, map[string]string{"code": userCode, "csrf_token": middleware.CSRFHash(sid2)})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("second user approve status %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "no longer valid") {
		t.Fatalf("second user approve body = %s", w.Body.String())
	}
}

func TestDeviceDenyStopsPoll(t *testing.T) {
	r := deviceTestRouter(t)
	deviceCode, userCode := startDevice(t, r)
	u := deviceTestUser(t, "denier", "admin")
	sid := deviceTestSession(t, u, "oidc")
	csrf := middleware.CSRFHash(sid)

	if w := postDeviceForm(t, r, "/auth/device/deny", "", map[string]string{"code": userCode, "csrf_token": csrf}); w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated deny status %d", w.Code)
	}
	if w := postDeviceForm(t, r, "/auth/device/deny", sid, map[string]string{"code": userCode, "csrf_token": "bad"}); w.Code != http.StatusForbidden {
		t.Fatalf("bad CSRF deny status %d", w.Code)
	}
	w := postDeviceForm(t, r, "/auth/device/deny", sid, map[string]string{"code": userCode, "csrf_token": csrf})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("deny status %d: %s", w.Code, w.Body.String())
	}
	if loc := w.Header().Get("Location"); loc != "/auth/device?code="+userCode+"&status=denied" {
		t.Fatalf("deny redirect = %q", loc)
	}
	if w := getDevicePage(t, r, sid, "?code="+userCode); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "cancelled") {
		t.Fatalf("denied page = %d %s", w.Code, w.Body.String())
	}

	w = postDevicePoll(t, r, deviceCode)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("denied poll status %d: %s", w.Code, w.Body.String())
	}
	if errCode := decodeDeviceJSON(t, w)["error"]; errCode != "access_denied" {
		t.Fatalf("denied poll error = %v", errCode)
	}
	// Repeating deny is idempotent.
	if w := postDeviceForm(t, r, "/auth/device/deny", sid, map[string]string{"code": userCode, "csrf_token": csrf}); w.Code != http.StatusSeeOther {
		t.Fatalf("repeat deny status %d", w.Code)
	}
	// Approving a denied request fails.
	if w := postDeviceForm(t, r, "/auth/device/approve", sid, map[string]string{"code": userCode, "csrf_token": csrf}); w.Code != http.StatusBadRequest {
		t.Fatalf("approve after deny status %d: %s", w.Code, w.Body.String())
	}
}

func TestDeviceExpiryAndInvalidCodes(t *testing.T) {
	r := deviceTestRouter(t)
	deviceCode, userCode := startDevice(t, r)
	u := deviceTestUser(t, "expireduser", "user")
	sid := deviceTestSession(t, u, "oidc")
	csrf := middleware.CSRFHash(sid)

	if _, err := db.DB.Exec(`UPDATE device_authorizations SET expires_at = ?`, time.Now().Add(-time.Minute).Unix()); err != nil {
		t.Fatalf("expire row: %v", err)
	}
	if w := getDevicePage(t, r, sid, "?code="+userCode); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "expired") {
		t.Fatalf("expired page = %d %s", w.Code, w.Body.String())
	}
	if w := postDeviceForm(t, r, "/auth/device/approve", sid, map[string]string{"code": userCode, "csrf_token": csrf}); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "expired") {
		t.Fatalf("expired approve = %d %s", w.Code, w.Body.String())
	}
	if err := db.DB.QueryRow(`SELECT expires_at FROM device_authorizations`).Scan(new(int64)); err != nil {
		t.Fatalf("row should still exist until poll: %v", err)
	}
	w := postDevicePoll(t, r, deviceCode)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expired poll status %d", w.Code)
	}
	if errCode := decodeDeviceJSON(t, w)["error"]; errCode != "expired_token" {
		t.Fatalf("expired poll error = %v", errCode)
	}
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM device_authorizations`).Scan(new(int)); err != nil {
		t.Fatalf("count: %v", err)
	}

	// Unknown code and malformed codes are invalid.
	if w := getDevicePage(t, r, sid, "?code=ABC234"); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "not valid") {
		t.Fatalf("unknown code page = %d %s", w.Code, w.Body.String())
	}
	if w := getDevicePage(t, r, sid, "?code=ABC"); w.Code != http.StatusBadRequest {
		t.Fatalf("short code page = %d", w.Code)
	}
	if w := postDeviceForm(t, r, "/auth/device/approve", sid, map[string]string{"code": "ABC", "csrf_token": csrf}); w.Code != http.StatusBadRequest {
		t.Fatalf("bad code approve = %d", w.Code)
	}
	if w := postDevicePoll(t, r, "not-a-real-device-code"); w.Code != http.StatusBadRequest || decodeDeviceJSON(t, w)["error"] != "invalid_grant" {
		t.Fatalf("unknown poll = %d %s", w.Code, w.Body.String())
	}
	if w := postDevicePoll(t, r, ""); w.Code != http.StatusBadRequest || decodeDeviceJSON(t, w)["error"] != "invalid_grant" {
		t.Fatalf("empty poll = %d %s", w.Code, w.Body.String())
	}
}

func TestDeviceApprovalPageManualEntryAndAuth(t *testing.T) {
	r := deviceTestRouter(t)
	u := deviceTestUser(t, "browser", "user")
	sid := deviceTestSession(t, u, "oidc")

	// Signed-out page redirects to the normal login preserving next.
	w := getDevicePage(t, r, "", "?code=K7M4QX")
	if w.Code != http.StatusSeeOther {
		t.Fatalf("signed-out page status %d", w.Code)
	}
	loc := w.Header().Get("Location")
	if !strings.HasPrefix(loc, "/login?next=") || !strings.Contains(loc, "%2Fauth%2Fdevice") {
		t.Fatalf("signed-out redirect = %q", loc)
	}

	// Signed-in page without a code offers manual entry forms with CSRF.
	w = getDevicePage(t, r, sid, "")
	if w.Code != http.StatusOK {
		t.Fatalf("entry page status %d: %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	csrf := middleware.CSRFHash(sid)
	for _, want := range []string{
		"Enter the 6-character code", `name="code"`, `maxlength="9"`, `placeholder="ABC123"`,
		`name="csrf_token" value="` + csrf + `"`, `action="/auth/device/approve"`, `action="/auth/device/deny"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("entry page missing %q", want)
		}
	}

	// Password sessions are retired unless break-glass is on.
	t.Setenv(middleware.PasswordFallbackEnvVar, "")
	pw := middleware.Store.CreateWithAuth(u.ID, u.Username, u.Role, "127.0.0.1", "password", "")
	if w := getDevicePage(t, r, pw, "?code=K7M4QX"); w.Code != http.StatusSeeOther {
		t.Fatalf("password session page status %d", w.Code)
	}
	if middleware.Store.Get(pw) != nil {
		t.Fatal("retired password session should be deleted")
	}
	if w := postDeviceForm(t, r, "/auth/device/approve", pw, map[string]string{"code": "K7M4QX"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("password session approve status %d", w.Code)
	}
}

func TestDeviceDeletedApproverDeniedOnPoll(t *testing.T) {
	r := deviceTestRouter(t)
	deviceCode, userCode := startDevice(t, r)
	u := deviceTestUser(t, "gone", "user")
	sid := deviceTestSession(t, u, "oidc")
	if w := postDeviceForm(t, r, "/auth/device/approve", sid, map[string]string{"code": userCode, "csrf_token": middleware.CSRFHash(sid)}); w.Code != http.StatusSeeOther {
		t.Fatalf("approve status %d", w.Code)
	}
	if _, err := db.DB.Exec(`UPDATE users SET username = ? WHERE id = ?`, "deleted-"+strconv.FormatInt(u.ID, 10), u.ID); err != nil {
		t.Fatalf("anonymise user: %v", err)
	}
	w := postDevicePoll(t, r, deviceCode)
	if w.Code != http.StatusBadRequest || decodeDeviceJSON(t, w)["error"] != "access_denied" {
		t.Fatalf("deleted approver poll = %d %s", w.Code, w.Body.String())
	}
}

func TestDeviceFailedApproveRateLimit(t *testing.T) {
	r := deviceTestRouter(t)
	_, userCode := startDevice(t, r)
	u := deviceTestUser(t, "bruteforce", "user")
	sid := deviceTestSession(t, u, "oidc")
	csrf := middleware.CSRFHash(sid)

	for i := 0; i < deviceApproveMaxFails; i++ {
		w := postDeviceForm(t, r, "/auth/device/approve", sid, map[string]string{"code": "ABC234", "csrf_token": csrf})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("failure %d status %d: %s", i, w.Code, w.Body.String())
		}
	}
	w := postDeviceForm(t, r, "/auth/device/approve", sid, map[string]string{"code": userCode, "csrf_token": csrf})
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("rate limited approve status %d: %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Retry-After") == "" {
		t.Fatal("rate limited approve missing Retry-After")
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("rate limited page Cache-Control = %q", w.Header().Get("Cache-Control"))
	}
}

func TestDeviceEndpointRateLimits(t *testing.T) {
	r := deviceTestRouter(t)
	for i := 0; i < 5; i++ {
		w := postDeviceStart(t, r, `{}`)
		if i < 5 && w.Code != http.StatusOK {
			t.Fatalf("start %d status %d: %s", i, w.Code, w.Body.String())
		}
	}
	w := postDeviceStart(t, r, `{}`)
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Fatalf("start rate limit status %d headers=%v body=%s", w.Code, w.Header(), w.Body.String())
	}

	ResetDeviceAuthForTest()
	for i := 0; i < 60; i++ {
		w := postDevicePoll(t, r, "unknown")
		if w.Code != http.StatusBadRequest {
			t.Fatalf("poll %d status %d: %s", i, w.Code, w.Body.String())
		}
	}
	w = postDevicePoll(t, r, "unknown")
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Fatalf("poll rate limit status %d headers=%v body=%s", w.Code, w.Header(), w.Body.String())
	}
}

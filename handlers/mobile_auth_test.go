package handlers

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"villum/db"
	"villum/handlers/testutil"
	"villum/middleware"
)

// fakeMobileOIDCProvider is a minimal OIDC provider for exercising the
// custom-tab handshake end to end without a real Authelia instance.
type fakeMobileOIDCProvider struct {
	server   *httptest.Server
	key      *rsa.PrivateKey
	clientID string
	mu       sync.Mutex
	nonces   map[string]string
}

func mobileB64URL(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func newFakeMobileOIDCProvider(t *testing.T) *fakeMobileOIDCProvider {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	f := &fakeMobileOIDCProvider{key: key, clientID: "dnd", nonces: map[string]string{}}
	f.server = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeMobileOIDCProvider) handle(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/.well-known/openid-configuration":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                f.server.URL,
			"authorization_endpoint":                f.server.URL + "/authorize",
			"token_endpoint":                        f.server.URL + "/token",
			"jwks_uri":                              f.server.URL + "/keys",
			"response_types_supported":              []string{"code"},
			"subject_types_supported":               []string{"public"},
			"id_token_signing_alg_values_supported": []string{"RS256"},
			"scopes_supported":                      []string{"openid", "email", "profile", "groups"},
		})
	case "/keys":
		e := big.NewInt(int64(f.key.PublicKey.E)).Bytes()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]any{{
				"kty": "RSA",
				"kid": "test",
				"use": "sig",
				"alg": "RS256",
				"n":   mobileB64URL(f.key.PublicKey.N.Bytes()),
				"e":   mobileB64URL(e),
			}},
		})
	case "/authorize":
		q := r.URL.Query()
		code, _ := oidcRandHex(8)
		f.mu.Lock()
		f.nonces[code] = q.Get("nonce")
		f.mu.Unlock()
		redirect, err := url.Parse(q.Get("redirect_uri"))
		if err != nil {
			http.Error(w, "bad redirect", http.StatusBadRequest)
			return
		}
		rq := redirect.Query()
		rq.Set("code", code)
		rq.Set("state", q.Get("state"))
		redirect.RawQuery = rq.Encode()
		http.Redirect(w, r, redirect.String(), http.StatusFound)
	case "/token":
		_ = r.ParseForm()
		code := r.PostForm.Get("code")
		f.mu.Lock()
		nonce := f.nonces[code]
		f.mu.Unlock()
		now := time.Now()
		claims := map[string]any{
			"iss":                f.server.URL,
			"sub":                "mobile-sub",
			"aud":                f.clientID,
			"exp":                now.Add(5 * time.Minute).Unix(),
			"iat":                now.Unix(),
			"nonce":              nonce,
			"email":              "oidc-mobile@example.com",
			"email_verified":     true,
			"name":               "OIDC Mobile",
			"preferred_username": "oidc_mobile",
			"groups":             []string{"users"},
		}
		header := mobileB64URL([]byte(`{"alg":"RS256","typ":"JWT","kid":"test"}`))
		payload, _ := json.Marshal(claims)
		signingInput := header + "." + mobileB64URL(payload)
		sum := sha256.Sum256([]byte(signingInput))
		sig, err := rsa.SignPKCS1v15(rand.Reader, f.key, crypto.SHA256, sum[:])
		if err != nil {
			http.Error(w, "sign", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "access-token",
			"token_type":   "Bearer",
			"expires_in":   300,
			"id_token":     signingInput + "." + mobileB64URL(sig),
		})
	default:
		http.NotFound(w, r)
	}
}

func resetOIDCCacheForTest() {
	oidcMu.Lock()
	oidcCache = nil
	oidcMu.Unlock()
}

func setupMobileOIDCTest(t *testing.T) (*gin.Engine, *fakeMobileOIDCProvider) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	testutil.NewDB(t)
	t.Cleanup(func() { testutil.CloseDB(t) })
	oldStore := middleware.Store
	middleware.Store = middleware.NewDBSessionStore(db.DB)
	t.Cleanup(func() { middleware.Store = oldStore })
	t.Setenv("SESSION_TTL", "2160h")

	clearOIDCEnv(t)
	fake := newFakeMobileOIDCProvider(t)
	t.Setenv("OIDC_ENABLED", "true")
	t.Setenv("OIDC_ISSUER_URL", fake.server.URL)
	t.Setenv("OIDC_CLIENT_ID", fake.clientID)
	t.Setenv("OIDC_CLIENT_SECRET", "secret")
	t.Setenv("OIDC_REDIRECT_URL", "http://dnd.test/api/auth/oidc/callback")
	resetOIDCCacheForTest()
	t.Cleanup(resetOIDCCacheForTest)

	r := gin.New()
	r.GET("/api/auth/oidc/login", OIDCLogin)
	r.GET("/api/auth/oidc/callback", OIDCCallback)
	r.POST("/api/auth/mobile/exchange", MobileAuthExchange)
	r.GET("/api/user/me", middleware.AuthRequired(), GetMe)
	return r, fake
}

type mobileFlow struct {
	loginCookies []*http.Cookie
	callbackPath string
}

// startMobileLogin runs OIDCLogin?mobile=1 and drives the fake IdP's
// /authorize redirect, returning the cookies plus the callback path the IdP
// would send the browser to.
func startMobileLogin(t *testing.T, r *gin.Engine, fake *fakeMobileOIDCProvider, mobile bool) mobileFlow {
	t.Helper()
	path := "/api/auth/oidc/login"
	if mobile {
		path += "?mobile=1"
	}
	login := httptest.NewRecorder()
	r.ServeHTTP(login, httptest.NewRequest(http.MethodGet, path, nil))
	if login.Code != http.StatusFound {
		t.Fatalf("login status %d: %s", login.Code, login.Body.String())
	}
	loginCookies := login.Result().Cookies()
	var mobileCookie *http.Cookie
	for _, c := range loginCookies {
		if c.Name == "oidc_mobile" {
			mobileCookie = c
		}
	}
	if mobile {
		if mobileCookie == nil || mobileCookie.Value != "1" {
			t.Fatalf("expected oidc_mobile=1 cookie, got %+v", mobileCookie)
		}
		if mobileCookie.MaxAge != 600 || mobileCookie.Path != "/" || !mobileCookie.HttpOnly || mobileCookie.SameSite != http.SameSiteLaxMode {
			t.Fatalf("unexpected oidc_mobile cookie attributes: %+v", mobileCookie)
		}
	}

	authorizeURL := login.Header().Get("Location")
	if !strings.HasPrefix(authorizeURL, fake.server.URL+"/authorize") {
		t.Fatalf("authorize location %q", authorizeURL)
	}
	noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := noRedirect.Get(authorizeURL)
	if err != nil {
		t.Fatalf("authorize request: %v", err)
	}
	defer resp.Body.Close()
	callbackURL := resp.Header.Get("Location")
	callback, err := url.Parse(callbackURL)
	if err != nil || callback.Query().Get("code") == "" || callback.Query().Get("state") == "" {
		t.Fatalf("callback location %q: %v", callbackURL, err)
	}
	return mobileFlow{loginCookies: loginCookies, callbackPath: callback.RequestURI()}
}

func serveCallback(t *testing.T, r *gin.Engine, flow mobileFlow) *httptest.ResponseRecorder {
	t.Helper()
	cb := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, flow.callbackPath, nil)
	for _, c := range flow.loginCookies {
		req.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
	}
	r.ServeHTTP(cb, req)
	if cb.Code != http.StatusFound {
		t.Fatalf("callback status %d: %s", cb.Code, cb.Body.String())
	}
	return cb
}

func mobileHandoffCode(t *testing.T, r *gin.Engine, flow mobileFlow) string {
	t.Helper()
	cb := serveCallback(t, r, flow)
	appRedirect := cb.Header().Get("Location")
	appURL, err := url.Parse(appRedirect)
	if err != nil || appURL.Scheme != "dnd" || appURL.Host != "auth" {
		t.Fatalf("mobile redirect %q: %v", appRedirect, err)
	}
	code := appURL.Query().Get("code")
	if code == "" {
		t.Fatalf("missing handoff code in %q", appRedirect)
	}
	// The callback must clear every OIDC flow cookie, including the mobile marker.
	for _, name := range []string{"oidc_state", "oidc_nonce", "oidc_verifier", "oidc_mobile"} {
		cleared := false
		for _, c := range cb.Result().Cookies() {
			if c.Name == name && c.MaxAge < 0 {
				cleared = true
			}
		}
		if !cleared {
			t.Fatalf("callback did not clear %s cookie", name)
		}
	}
	// No browser session cookie is issued on the mobile callback itself.
	for _, c := range cb.Result().Cookies() {
		if c.Name == "session" && c.Value != "" && c.MaxAge >= 0 {
			t.Fatalf("mobile callback must not create a browser session cookie: %+v", c)
		}
	}
	return code
}

func postMobileExchange(t *testing.T, r *gin.Engine, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/mobile/exchange", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func TestMobileOIDCCallbackAndExchange(t *testing.T) {
	r, fake := setupMobileOIDCTest(t)

	flow := startMobileLogin(t, r, fake, true)
	code := mobileHandoffCode(t, r, flow)
	if len(code) != 43 {
		t.Fatalf("expected 32-byte base64.RawURLEncoding code (43 chars), got len %d: %q", len(code), code)
	}

	// Raw code must never be stored; only its SHA-256 hex is.
	var codeHash, createdAt, expiresAt string
	var userID int64
	var usedAt *string
	if err := db.DB.QueryRow(
		`SELECT code_hash, user_id, created_at, expires_at, used_at FROM mobile_auth_codes`,
	).Scan(&codeHash, &userID, &createdAt, &expiresAt, &usedAt); err != nil {
		t.Fatalf("read mobile_auth_codes: %v", err)
	}
	if codeHash == code || len(codeHash) != 64 || codeHash != hashMobileAuthCode(code) {
		t.Fatalf("code hash not stored as SHA-256 hex: %q", codeHash)
	}
	if usedAt != nil {
		t.Fatalf("fresh code must be unused, got used_at=%v", *usedAt)
	}
	exp, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		t.Fatalf("parse expiry %q: %v", expiresAt, err)
	}
	if remaining := time.Until(exp); remaining < 110*time.Second || remaining > 125*time.Second {
		t.Fatalf("code expiry remaining = %s, want ~2m", remaining)
	}

	// Redeem the code for a normal session cookie and JSON body.
	w := postMobileExchange(t, r, `{"code":`+mustJSONString(code)+`}`)
	if w.Code != http.StatusOK {
		t.Fatalf("exchange status %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Session string `json:"session"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode exchange body: %v (%s)", err, w.Body.String())
	}
	if resp.Session == "" {
		t.Fatal("exchange response missing session")
	}
	var sessionCookie *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == "session" {
			sessionCookie = c
		}
	}
	if sessionCookie == nil || sessionCookie.Value != resp.Session {
		t.Fatalf("session cookie %+v does not match response %q", sessionCookie, resp.Session)
	}
	const wantMaxAge = 90 * 24 * 60 * 60
	if sessionCookie.MaxAge != wantMaxAge {
		t.Fatalf("session cookie MaxAge = %d, want %d", sessionCookie.MaxAge, wantMaxAge)
	}
	if sessionCookie.HttpOnly != true || sessionCookie.SameSite != http.SameSiteLaxMode || sessionCookie.Path != "/" {
		t.Fatalf("unexpected session cookie attributes: %+v", sessionCookie)
	}
	if remaining := time.Until(sessionCookie.Expires); remaining < 89*24*time.Hour || remaining > 91*24*time.Hour {
		t.Fatalf("session cookie Expires in %s, want ~90d", remaining)
	}

	sess := middleware.Store.Get(resp.Session)
	if sess == nil {
		t.Fatal("exchanged session not found in store")
	}
	if sess.AuthMethod != "oidc" || sess.UserID != userID || sess.OIDCSub != fake.server.URL+"|mobile-sub" {
		t.Fatalf("unexpected exchanged session: %+v", sess)
	}
	var dbExpiresRaw string
	if err := db.DB.QueryRow(`SELECT expires_at FROM auth_sessions WHERE id = ?`, resp.Session).Scan(&dbExpiresRaw); err != nil {
		t.Fatalf("query auth_sessions: %v", err)
	}
	dbExpires, err := time.Parse(time.RFC3339, dbExpiresRaw)
	if err != nil {
		t.Fatalf("parse session expiry: %v", err)
	}
	if remaining := time.Until(dbExpires); remaining < 89*24*time.Hour || remaining > 91*24*time.Hour {
		t.Fatalf("stored session remaining = %s, want ~90d", remaining)
	}

	// The issued session authenticates against normal protected routes.
	me := httptest.NewRecorder()
	meReq := httptest.NewRequest(http.MethodGet, "/api/user/me", nil)
	meReq.AddCookie(&http.Cookie{Name: "session", Value: resp.Session})
	r.ServeHTTP(me, meReq)
	if me.Code != http.StatusOK {
		t.Fatalf("me status %d: %s", me.Code, me.Body.String())
	}
	if !strings.Contains(me.Body.String(), `"username":"oidc_mobile"`) {
		t.Fatalf("unexpected /api/user/me body: %s", me.Body.String())
	}

	// The code is single use: replaying it fails and creates no second session.
	var sessionsBefore int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM auth_sessions`).Scan(&sessionsBefore); err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	replay := postMobileExchange(t, r, `{"code":`+mustJSONString(code)+`}`)
	if replay.Code != http.StatusBadRequest {
		t.Fatalf("replay status %d, want 400: %s", replay.Code, replay.Body.String())
	}
	var errResp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(replay.Body.Bytes(), &errResp); err != nil || errResp.Error == "" {
		t.Fatalf("replay error body %q: %v", replay.Body.String(), err)
	}
	var sessionsAfter int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM auth_sessions`).Scan(&sessionsAfter); err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if sessionsAfter != sessionsBefore {
		t.Fatalf("replay created a session: before=%d after=%d", sessionsBefore, sessionsAfter)
	}
}

func TestMobileAuthExchangeRejectsExpiredCode(t *testing.T) {
	r, fake := setupMobileOIDCTest(t)
	flow := startMobileLogin(t, r, fake, true)
	code := mobileHandoffCode(t, r, flow)

	past := time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)
	if _, err := db.DB.Exec(`UPDATE mobile_auth_codes SET expires_at = ? WHERE code_hash = ?`, past, hashMobileAuthCode(code)); err != nil {
		t.Fatalf("expire code: %v", err)
	}
	w := postMobileExchange(t, r, `{"code":`+mustJSONString(code)+`}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expired code status %d, want 400: %s", w.Code, w.Body.String())
	}
	var count int
	if err := db.DB.QueryRow(`SELECT COUNT(*) FROM auth_sessions`).Scan(&count); err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if count != 0 {
		t.Fatalf("expired code must not create a session, got %d", count)
	}
	if got := postMobileExchange(t, r, `{}`); got.Code != http.StatusBadRequest {
		t.Fatalf("missing code status %d, want 400", got.Code)
	}
	if got := postMobileExchange(t, r, `{"code":"does-not-exist"}`); got.Code != http.StatusBadRequest {
		t.Fatalf("unknown code status %d, want 400", got.Code)
	}
}

func TestMobileAuthCodeConcurrentExchangeOnlySucceedsOnce(t *testing.T) {
	r, fake := setupMobileOIDCTest(t)
	flow := startMobileLogin(t, r, fake, true)
	code := mobileHandoffCode(t, r, flow)
	body := `{"code":` + mustJSONString(code) + `}`

	start := make(chan struct{})
	results := make(chan int, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			w := postMobileExchange(t, r, body)
			results <- w.Code
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	ok, bad := 0, 0
	for code := range results {
		switch code {
		case http.StatusOK:
			ok++
		case http.StatusBadRequest:
			bad++
		}
	}
	if ok != 1 || bad != 1 {
		t.Fatalf("concurrent exchange results: ok=%d bad=%d, want 1 each", ok, bad)
	}
}

func TestMobileCallbackErrorRedirectsToAppAndClearsCookies(t *testing.T) {
	r, fake := setupMobileOIDCTest(t)
	login := httptest.NewRecorder()
	r.ServeHTTP(login, httptest.NewRequest(http.MethodGet, "/api/auth/oidc/login?mobile=1", nil))
	if login.Code != http.StatusFound {
		t.Fatalf("login status %d", login.Code)
	}
	_ = fake

	cb := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/auth/oidc/callback?state=wrong", nil)
	for _, c := range login.Result().Cookies() {
		req.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
	}
	r.ServeHTTP(cb, req)
	if cb.Code != http.StatusFound {
		t.Fatalf("callback status %d: %s", cb.Code, cb.Body.String())
	}
	loc := cb.Header().Get("Location")
	u, err := url.Parse(loc)
	if err != nil || u.Scheme != "dnd" || u.Host != "auth" || u.Query().Get("error") == "" {
		t.Fatalf("expected dnd://auth?error=..., got %q (%v)", loc, err)
	}
	for _, name := range []string{"oidc_state", "oidc_nonce", "oidc_verifier", "oidc_mobile"} {
		cleared := false
		for _, c := range cb.Result().Cookies() {
			if c.Name == name && c.MaxAge < 0 {
				cleared = true
			}
		}
		if !cleared {
			t.Fatalf("mobile error callback did not clear %s cookie", name)
		}
	}
}

func mustJSONString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

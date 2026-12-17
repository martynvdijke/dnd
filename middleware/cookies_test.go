package middleware

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestSetSessionCookieUsesTTLForMaxAgeAndExpires(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv(SessionTTLEnvVar, "30m")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/", nil)
	SetSessionCookie(c, "sess123", SessionCookieMaxAge())

	header := w.Header().Get("Set-Cookie")
	for _, want := range []string{
		"session=sess123",
		"Max-Age=1800",
		"Path=/",
		"HttpOnly",
		"SameSite=Lax",
		"Expires=",
	} {
		if !strings.Contains(header, want) {
			t.Fatalf("Set-Cookie %q missing %q", header, want)
		}
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected 1 cookie, got %d", len(cookies))
	}
	if cookies[0].MaxAge != 1800 {
		t.Fatalf("cookie MaxAge = %d, want 1800", cookies[0].MaxAge)
	}
	if remaining := time.Until(cookies[0].Expires); remaining < 29*time.Minute || remaining > 31*time.Minute {
		t.Fatalf("cookie Expires in %s, want ~30m", remaining)
	}
}

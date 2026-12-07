package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"villum/handlers/testutil"
)

const testServiceAccount = `{"type":"service_account","project_id":"demo-project",` +
	`"client_email":"firebase-adminsdk@demo-project.iam.gserviceaccount.com",` +
	`"private_key":"-----BEGIN PRIVATE KEY-----\nMIIB\n-----END PRIVATE KEY-----\n",` +
	`"token_uri":"https://oauth2.googleapis.com/token"}`

func fcmRouter() *gin.Engine {
	return testutil.NewRouter(func(r *gin.RouterGroup) {
		r.GET("/push-settings", GetPushSettings)
		r.POST("/push-settings", SavePushSettings)
		r.GET("/push/config", GetPushConfig)
		r.POST("/push/devices", RegisterPushDevice)
		r.DELETE("/push/devices", UnregisterPushDevice)
		r.POST("/test-fcm", TestFCM)
	})
}

// enableTestFCM stores a complete configuration through the admin handler.
func enableTestFCM(t *testing.T, r *gin.Engine) {
	t.Helper()
	testutil.AssertStatus(t, testutil.PostJSON(t, r, "/api/push-settings", map[string]any{
		"fcm_enabled":                  true,
		"fcm_service_account":          testServiceAccount,
		"firebase_api_key":             "AIzaTestKey",
		"firebase_app_id":              "1:1234567890:android:abc123",
		"firebase_messaging_sender_id": "1234567890",
	}), http.StatusOK)
}

func TestPushConfigDisabledByDefault(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	r := fcmRouter()

	var m map[string]any
	testutil.ParseJSON(t, testutil.Get(t, r, "/api/push/config"), &m)
	testutil.AssertField(t, m, "enabled", false)
	if _, ok := m["firebase"]; ok {
		t.Fatal("disabled config must not expose firebase options")
	}

	// A token cannot be registered while the server has no configuration.
	w := testutil.PostJSON(t, r, "/api/push/devices", map[string]any{"token": "tok"})
	testutil.AssertStatus(t, w, http.StatusServiceUnavailable)
}

func TestPushConfigExposesClientOptionsButNotServiceAccount(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	r := fcmRouter()
	enableTestFCM(t, r)

	w := testutil.Get(t, r, "/api/push/config")
	testutil.AssertStatus(t, w, http.StatusOK)
	var m map[string]any
	testutil.ParseJSON(t, w, &m)
	testutil.AssertField(t, m, "enabled", true)
	firebase, ok := m["firebase"].(map[string]any)
	if !ok {
		t.Fatal("enabled config has no firebase block")
	}
	testutil.AssertField(t, firebase, "project_id", "demo-project")
	testutil.AssertField(t, firebase, "api_key", "AIzaTestKey")

	// The admin view must report the service account only as stored.
	view := testutil.Get(t, r, "/api/push-settings")
	testutil.AssertStatus(t, view, http.StatusOK)
	if body := view.Body.String(); strings.Contains(body, "PRIVATE KEY") {
		t.Fatal("service account leaked in push settings response")
	}
}

func TestSavePushSettingsKeepsStoredFCMValuesWhenFieldsAreBlank(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	r := fcmRouter()
	enableTestFCM(t, r)

	// The admin form posts every FCM key on each save; blanks mean "keep".
	testutil.AssertStatus(t, testutil.PostJSON(t, r, "/api/push-settings", map[string]any{
		"subject":                      "mailto:dm@example.com",
		"fcm_enabled":                  true,
		"fcm_project_id":               "",
		"firebase_api_key":             "",
		"firebase_app_id":              "",
		"firebase_messaging_sender_id": "",
	}), http.StatusOK)

	var m map[string]any
	testutil.ParseJSON(t, testutil.Get(t, r, "/api/push-settings"), &m)
	testutil.AssertField(t, m, "fcm_enabled", true)
	testutil.AssertField(t, m, "fcm_project_id", "demo-project")
	testutil.AssertField(t, m, "firebase_api_key", "AIzaTestKey")
	testutil.AssertField(t, m, "has_fcm_service_account", true)

	// Clearing the service account disables FCM in the same request rather
	// than failing: the admin form says so, and nothing can be sent without it.
	testutil.AssertStatus(t, testutil.PostJSON(t, r, "/api/push-settings", map[string]any{
		"clear_fcm_service_account": true,
		"fcm_enabled":               true,
	}), http.StatusOK)
	testutil.ParseJSON(t, testutil.Get(t, r, "/api/push-settings"), &m)
	testutil.AssertField(t, m, "fcm_enabled", false)
	testutil.AssertField(t, m, "has_fcm_service_account", false)
}

func TestPushDeviceLifecycle(t *testing.T) {
	testutil.NewDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	r := fcmRouter()
	enableTestFCM(t, r)

	body := map[string]any{"token": "token-1", "device_name": "Pixel", "app_version": "1.0"}
	testutil.AssertStatus(t, testutil.PostJSON(t, r, "/api/push/devices", body), http.StatusCreated)

	// Re-registering the same token refreshes it instead of duplicating.
	testutil.AssertStatus(t, testutil.PostJSON(t, r, "/api/push/devices", body), http.StatusCreated)
	if got := testutil.CountRows(t, "push_devices"); got != 1 {
		t.Fatalf("expected 1 device row, got %d", got)
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/push/devices",
		testutil.JSONBody(map[string]any{"token": "token-1"}))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	testutil.AssertStatus(t, w, http.StatusNoContent)
	if got := testutil.CountRows(t, "push_devices"); got != 0 {
		t.Fatalf("expected 0 device rows, got %d", got)
	}
}

package handlers

// Firebase Cloud Messaging (FCM) delivery for the Android app.
//
// The Flutter client ships without a google-services.json: it fetches the
// public FirebaseOptions from GET /api/push/config after sign-in, initialises
// Firebase at runtime, and registers its FCM token through the authenticated
// push-device endpoints below. Server-side sends use the HTTP v1 API with a
// service account stored in app_settings, encrypted with the repo's existing
// crypto package when AI_ENCRYPTION_KEY is configured.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"villum/crypto"
	"villum/db"
)

// app_settings keys for the FCM configuration.
const (
	settingFCMEnabled        = "fcm_enabled"
	settingFCMProjectID      = "fcm_project_id"
	settingFCMClientEmail    = "fcm_client_email"
	settingFCMServiceAccount = "fcm_service_account"
	settingFirebaseAPIKey    = "firebase_api_key"
	settingFirebaseAppID     = "firebase_app_id"
	settingFirebaseSenderID  = "firebase_sender_id"
)

const (
	fcmScope          = "https://www.googleapis.com/auth/firebase.messaging"
	fcmEndpointFormat = "https://fcm.googleapis.com/v1/projects/%s/messages:send"
	fcmHTTPTimeout    = 10 * time.Second
	fcmTokenURI       = "https://oauth2.googleapis.com/token"
	maxFCMTokenLength = 4096
)

// fcmConfig is the effective server-side configuration, including the
// decrypted service account. It is never logged or returned to a client.
type fcmConfig struct {
	Enabled        bool
	ProjectID      string
	ClientEmail    string
	ServiceAccount string
	APIKey         string
	AppID          string
	SenderID       string
}

// clientReady reports whether the Flutter client can start Firebase from the
// configuration exposed by GET /api/push/config.
func (c fcmConfig) clientReady() bool {
	return c.Enabled &&
		c.APIKey != "" &&
		c.AppID != "" &&
		c.SenderID != "" &&
		c.ProjectID != ""
}

// loadFCMConfig reads and decrypts the stored configuration. ok is false when
// FCM is switched off or the service account is missing/unreadable.
func loadFCMConfig() (fcmConfig, bool) {
	enabled, _ := appSetting(settingFCMEnabled)
	if enabled != "1" {
		return fcmConfig{}, false
	}
	encrypted, ok := appSetting(settingFCMServiceAccount)
	if !ok || encrypted == "" {
		return fcmConfig{}, false
	}
	account, err := crypto.Decrypt(encrypted)
	if err != nil || strings.TrimSpace(account) == "" {
		return fcmConfig{}, false
	}
	projectID, _ := appSetting(settingFCMProjectID)
	clientEmail, _ := appSetting(settingFCMClientEmail)
	apiKey, _ := appSetting(settingFirebaseAPIKey)
	appID, _ := appSetting(settingFirebaseAppID)
	senderID, _ := appSetting(settingFirebaseSenderID)
	return fcmConfig{
		Enabled:        true,
		ProjectID:      strings.TrimSpace(projectID),
		ClientEmail:    strings.TrimSpace(clientEmail),
		ServiceAccount: account,
		APIKey:         strings.TrimSpace(apiKey),
		AppID:          strings.TrimSpace(appID),
		SenderID:       strings.TrimSpace(senderID),
	}, true
}

// ─── FCM HTTP v1 sender ───

type fcmSender struct {
	endpoint string
	tokens   oauth2.TokenSource
	client   *http.Client
}

var fcmSenderCache struct {
	mu     sync.Mutex
	key    string
	sender *fcmSender
}

func fcmSenderKey(cfg fcmConfig) string {
	sum := sha256.Sum256([]byte(cfg.ServiceAccount))
	return cfg.ProjectID + ":" + hex.EncodeToString(sum[:])
}

// getFCMSender builds (or reuses) an HTTP v1 sender. The token source caches
// the OAuth2 access token, so repeated sends do not call Google each time.
func getFCMSender(cfg fcmConfig) (*fcmSender, error) {
	key := fcmSenderKey(cfg)
	fcmSenderCache.mu.Lock()
	defer fcmSenderCache.mu.Unlock()
	if fcmSenderCache.sender != nil && fcmSenderCache.key == key {
		return fcmSenderCache.sender, nil
	}

	creds, err := google.CredentialsFromJSON(context.Background(), []byte(cfg.ServiceAccount), fcmScope)
	if err != nil {
		return nil, fmt.Errorf("fcm: parse service account: %w", err)
	}
	projectID := cfg.ProjectID
	if projectID == "" {
		projectID = creds.ProjectID
	}
	if projectID == "" {
		return nil, errors.New("fcm: project id is required")
	}

	sender := &fcmSender{
		endpoint: fmt.Sprintf(fcmEndpointFormat, projectID),
		tokens:   oauth2.ReuseTokenSource(nil, creds.TokenSource),
		client:   &http.Client{Timeout: fcmHTTPTimeout},
	}
	fcmSenderCache.key = key
	fcmSenderCache.sender = sender
	return sender, nil
}

func resetFCMSenderCache() {
	fcmSenderCache.mu.Lock()
	fcmSenderCache.key = ""
	fcmSenderCache.sender = nil
	fcmSenderCache.mu.Unlock()
}

type fcmNotification struct {
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
}

type fcmAndroid struct {
	Priority string `json:"priority,omitempty"`
}

type fcmMessageBody struct {
	Token        string            `json:"token"`
	Notification *fcmNotification  `json:"notification,omitempty"`
	Data         map[string]string `json:"data,omitempty"`
	Android      *fcmAndroid       `json:"android,omitempty"`
}

type fcmRequest struct {
	Message fcmMessageBody `json:"message"`
}

type fcmSendResult struct {
	Permanent bool
	Err       error
}

func buildFCMMessage(token string, payload PushPayload) fcmMessageBody {
	data := make(map[string]string, len(payload.Data)+2)
	for k, v := range payload.Data {
		data[k] = v
	}
	data["url"] = payload.URL
	if payload.Tag != "" {
		data["tag"] = payload.Tag
	}
	return fcmMessageBody{
		Token: token,
		Notification: &fcmNotification{
			Title: payload.Title,
			Body:  payload.Body,
		},
		Data:    data,
		Android: &fcmAndroid{Priority: "high"},
	}
}

// sendFCMToToken delivers one message. It never retries; a permanent failure
// means the token is gone and the caller must delete it.
func sendFCMToToken(ctx context.Context, sender *fcmSender, token string, payload PushPayload) fcmSendResult {
	if token == "" {
		return fcmSendResult{Err: errors.New("fcm: empty token")}
	}
	body, err := json.Marshal(fcmRequest{Message: buildFCMMessage(token, payload)})
	if err != nil {
		return fcmSendResult{Err: err}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sender.endpoint, bytes.NewReader(body))
	if err != nil {
		return fcmSendResult{Err: err}
	}
	req.Header.Set("Content-Type", "application/json")

	accessToken, err := sender.tokens.Token()
	if err != nil {
		return fcmSendResult{Err: errors.New("fcm: access token unavailable")}
	}
	req.Header.Set("Authorization", "Bearer "+accessToken.AccessToken)

	resp, err := sender.client.Do(req)
	if err != nil {
		return fcmSendResult{Err: err}
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return fcmSendResult{}
	}
	permanent, message := classifyFCM(resp.StatusCode, raw)
	return fcmSendResult{
		Permanent: permanent,
		Err:       fmt.Errorf("fcm: HTTP %d: %s", resp.StatusCode, message),
	}
}

type fcmErrorEnvelope struct {
	Error struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}

// classifyFCM marks tokens FCM says are no longer registered as permanent.
func classifyFCM(status int, body []byte) (bool, string) {
	message := http.StatusText(status)
	var env fcmErrorEnvelope
	if err := json.Unmarshal(body, &env); err == nil && env.Error.Message != "" {
		message = env.Error.Message
	}
	switch {
	case status == http.StatusNotFound:
		return true, message
	case env.Error.Status == "NOT_FOUND" || env.Error.Status == "UNREGISTERED":
		return true, message
	case env.Error.Status == "INVALID_ARGUMENT" &&
		strings.Contains(strings.ToLower(message), "registration token"):
		return true, message
	}
	return false, message
}

// ─── Device storage ───

func deviceTokensForUser(userID int64) ([]string, error) {
	rows, err := db.DB.Query("SELECT token FROM push_devices WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tokens []string
	for rows.Next() {
		var token string
		if err := rows.Scan(&token); err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}
	return tokens, rows.Err()
}

func deletePushDeviceToken(token string) {
	db.DB.Exec("DELETE FROM push_devices WHERE token = ?", token)
}

// SendFCMToUser delivers a payload to every Android device registered by a
// user and prunes tokens FCM reports as permanently invalid. It returns the
// number of successful deliveries.
func SendFCMToUser(userID int64, payload PushPayload) int {
	cfg, ok := loadFCMConfig()
	if !ok {
		return 0
	}
	sender, err := getFCMSender(cfg)
	if err != nil {
		return 0
	}
	tokens, err := deviceTokensForUser(userID)
	if err != nil {
		return 0
	}
	sent := 0
	for _, token := range tokens {
		result := sendFCMToToken(context.Background(), sender, token, payload)
		switch {
		case result.Err == nil:
			sent++
		case result.Permanent:
			deletePushDeviceToken(token)
		}
	}
	return sent
}

// ─── Client configuration endpoint ───

// GetPushConfig exposes the non-secret Firebase client options. The Flutter
// app calls it after login; an unconfigured server answers enabled=false and
// the app quietly leaves push off.
func GetPushConfig(c *gin.Context) {
	cfg, ok := loadFCMConfig()
	c.Header("Cache-Control", "no-store")
	response := gin.H{"enabled": false, "android": true}
	if ok && cfg.clientReady() {
		response["enabled"] = true
		response["firebase"] = gin.H{
			"api_key":             cfg.APIKey,
			"app_id":              cfg.AppID,
			"messaging_sender_id": cfg.SenderID,
			"project_id":          cfg.ProjectID,
		}
	}
	c.JSON(http.StatusOK, response)
}

// ─── Device registration endpoints ───

type pushDeviceRequest struct {
	Token      string `json:"token"`
	Platform   string `json:"platform"`
	DeviceName string `json:"device_name"`
	AppVersion string `json:"app_version"`
}

// RegisterPushDevice stores or refreshes the authenticated user's FCM token.
func RegisterPushDevice(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid, ok := userID.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req pushDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	token := strings.TrimSpace(req.Token)
	if token == "" || len(token) > maxFCMTokenLength {
		c.JSON(http.StatusBadRequest, gin.H{"error": "token is required"})
		return
	}
	platform := strings.TrimSpace(req.Platform)
	if platform == "" {
		platform = "android"
	}
	if platform != "android" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "platform must be android"})
		return
	}
	if cfg, ok := loadFCMConfig(); !ok || !cfg.clientReady() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "push is not configured"})
		return
	}

	if _, err := db.DB.Exec(`
		INSERT INTO push_devices (user_id, token, platform, device_name, app_version)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(token) DO UPDATE SET
			user_id = excluded.user_id,
			platform = excluded.platform,
			device_name = excluded.device_name,
			app_version = excluded.app_version,
			updated_at = datetime('now')`,
		uid, token, platform, strings.TrimSpace(req.DeviceName), strings.TrimSpace(req.AppVersion)); err != nil {
		InternalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status": "registered"})
}

// UnregisterPushDevice removes a token belonging to the caller. Idempotent.
func UnregisterPushDevice(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid, ok := userID.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req struct {
		Token string `json:"token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	token := strings.TrimSpace(req.Token)
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "token is required"})
		return
	}
	db.DB.Exec("DELETE FROM push_devices WHERE token = ? AND user_id = ?", token, uid)
	c.Status(http.StatusNoContent)
}

// ─── Admin configuration ───

// fcmAdminView is the sanitized configuration reported to the admin UI. The
// service account is only reported as present/absent.
type fcmAdminView struct {
	Enabled           bool
	ProjectID         string
	ClientEmail       string
	APIKey            string
	AppID             string
	SenderID          string
	HasServiceAccount bool
	Ready             bool
}

func currentFCMAdminView() fcmAdminView {
	enabled, _ := appSetting(settingFCMEnabled)
	projectID, _ := appSetting(settingFCMProjectID)
	clientEmail, _ := appSetting(settingFCMClientEmail)
	apiKey, _ := appSetting(settingFirebaseAPIKey)
	appID, _ := appSetting(settingFirebaseAppID)
	senderID, _ := appSetting(settingFirebaseSenderID)
	account, _ := appSetting(settingFCMServiceAccount)
	view := fcmAdminView{
		Enabled:           enabled == "1",
		ProjectID:         projectID,
		ClientEmail:       clientEmail,
		APIKey:            apiKey,
		AppID:             appID,
		SenderID:          senderID,
		HasServiceAccount: account != "",
	}
	if cfg, ok := loadFCMConfig(); ok {
		view.Ready = cfg.clientReady()
	}
	return view
}

type serviceAccountFields struct {
	Type        string `json:"type"`
	ProjectID   string `json:"project_id"`
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`
}

// parseServiceAccount validates the pasted JSON enough that a malformed key
// fails at save time instead of at the first send.
func parseServiceAccount(raw string) (projectID, clientEmail string, err error) {
	var fields serviceAccountFields
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		return "", "", errors.New("service account must be valid JSON")
	}
	if strings.TrimSpace(fields.ProjectID) == "" ||
		strings.TrimSpace(fields.ClientEmail) == "" ||
		strings.TrimSpace(fields.PrivateKey) == "" {
		return "", "", errors.New("service account JSON must contain project_id, client_email and private_key")
	}
	return strings.TrimSpace(fields.ProjectID), strings.TrimSpace(fields.ClientEmail), nil
}

// saveFCMSettings persists the FCM block when the request carries any FCM
// field, leaving the configuration untouched otherwise. It returns an error
// suitable for a 400 response.
func saveFCMSettings(req savePushSettingsRequest) error {
	hasBlock := req.FCMEnabled != nil ||
		req.ClearFCMServiceAccount ||
		strings.TrimSpace(req.FCMServiceAccount) != "" ||
		strings.TrimSpace(req.FCMProjectID) != "" ||
		strings.TrimSpace(req.FCMClientEmail) != "" ||
		strings.TrimSpace(req.FirebaseAPIKey) != "" ||
		strings.TrimSpace(req.FirebaseAppID) != "" ||
		strings.TrimSpace(req.FirebaseSenderID) != ""
	if !hasBlock {
		return nil
	}

	// A blank field means "keep the stored value": the admin form posts every
	// FCM key on each save, including when the operator only edits the VAPID
	// fields, so blanks must never wipe a working configuration.
	existing := func(key string) string {
		value, _ := appSetting(key)
		return value
	}
	keep := func(value, key string) string {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
		return existing(key)
	}

	projectID := keep(req.FCMProjectID, settingFCMProjectID)
	clientEmail := keep(req.FCMClientEmail, settingFCMClientEmail)
	apiKey := keep(req.FirebaseAPIKey, settingFirebaseAPIKey)
	appID := keep(req.FirebaseAppID, settingFirebaseAppID)
	senderID := keep(req.FirebaseSenderID, settingFirebaseSenderID)

	account := strings.TrimSpace(req.FCMServiceAccount)
	if account != "" {
		parsedProject, parsedEmail, err := parseServiceAccount(account)
		if err != nil {
			return err
		}
		if strings.TrimSpace(req.FCMProjectID) == "" {
			projectID = parsedProject
		}
		if strings.TrimSpace(req.FCMClientEmail) == "" {
			clientEmail = parsedEmail
		}
		if encrypted, err := crypto.Encrypt(account); err == nil {
			if err := setAppSetting(settingFCMServiceAccount, encrypted); err != nil {
				return errors.New("failed to save FCM settings")
			}
		} else {
			return errors.New("failed to encrypt the service account")
		}
	} else if req.ClearFCMServiceAccount {
		deleteAppSetting(settingFCMServiceAccount)
		clientEmail = ""
	}

	enabled := false
	if req.FCMEnabled != nil {
		enabled = *req.FCMEnabled
	} else if stored, ok := appSetting(settingFCMEnabled); ok {
		enabled = stored == "1"
	}
	if req.ClearFCMServiceAccount {
		enabled = false
	}
	if enabled {
		if _, ok := appSetting(settingFCMServiceAccount); !ok {
			return errors.New("a service account is required before FCM can be enabled")
		}
		if projectID == "" || apiKey == "" || appID == "" || senderID == "" {
			return errors.New("project id, API key, app id and sender id are required before FCM can be enabled")
		}
	}

	updates := map[string]string{
		settingFCMEnabled:       boolSetting(enabled),
		settingFCMProjectID:     projectID,
		settingFCMClientEmail:   clientEmail,
		settingFirebaseAPIKey:   apiKey,
		settingFirebaseAppID:    appID,
		settingFirebaseSenderID: senderID,
	}
	for key, value := range updates {
		if err := setAppSetting(key, value); err != nil {
			return errors.New("failed to save FCM settings")
		}
	}
	resetFCMSenderCache()
	return nil
}

// TestFCM sends a test notification to the calling admin's own Android
// devices, so delivery can be verified without a second account.
func TestFCM(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid, ok := userID.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	if _, ok := loadFCMConfig(); !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "FCM is not configured"})
		return
	}
	sent := SendFCMToUser(uid, PushPayload{
		Title: "Villum test notification",
		Body:  "If you can read this, Android push works.",
		URL:   "/",
		Tag:   "villum-test",
	})
	c.JSON(http.StatusOK, gin.H{"sent": sent})
}

// boolSetting renders a bool as the app_settings 1/0 convention.
func boolSetting(value bool) string {
	if value {
		return "1"
	}
	return "0"
}

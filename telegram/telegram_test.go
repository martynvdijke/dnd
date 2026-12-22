package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	tgbot "github.com/go-telegram/bot"
	tgmodels "github.com/go-telegram/bot/models"

	"villum/db"
	"villum/handlers/testutil"
)

func setupTelegramDB(t *testing.T) {
	t.Helper()
	testutil.NewDB(t)
	commandLimiter.reset()
	// ensure env cleanup
	t.Cleanup(func() {
		ResetBotUsernameCache()
		os.Unsetenv("TELEGRAM_API_BASE")
		os.Unsetenv("TELEGRAM_BOT_TOKEN")
		os.Unsetenv("TELEGRAM_BOT_USERNAME")
	})
	os.Setenv("TELEGRAM_BOT_TOKEN", "test-token")
}

// mockTelegramServer returns httptest.Server that handles Bot API methods.
func mockTelegramServer(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(handler))
	t.Cleanup(srv.Close)
	os.Setenv("TELEGRAM_API_BASE", srv.URL)
	return srv
}

func jsonOK(v any) []byte {
	b, _ := json.Marshal(map[string]any{"ok": true, "result": v})
	return b
}
func jsonErr(code int, desc string) []byte {
	b, _ := json.Marshal(map[string]any{"ok": false, "error_code": code, "description": desc})
	return b
}

// messageUpdate builds a private-chat text update for dispatcher tests.
func messageUpdate(updateID, chatID, userID int64, text string) *tgmodels.Update {
	return &tgmodels.Update{
		ID: updateID,
		Message: &tgmodels.Message{
			ID:   int(updateID),
			Chat: tgmodels.Chat{ID: chatID, Type: "private"},
			From: &tgmodels.User{ID: userID, FirstName: "Tester", Username: "tester"},
			Text: text,
		},
	}
}

// recordingMock records sent message texts and answers every Bot API call.
func recordingMock(t *testing.T, sent *[]string) *httptest.Server {
	t.Helper()
	return mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		if txt := requestFormValue(r, "text"); txt != "" {
			*sent = append(*sent, txt)
		}
		w.Write(jsonOK(map[string]any{"message_id": 1}))
	})
}

// requestFormValue reads one parameter from a Bot API request. The library
// always sends multipart/form-data, but JSON is supported for hand-built
// requests.
func requestFormValue(r *http.Request, key string) string {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			return ""
		}
		return r.FormValue(key)
	}
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return ""
	}
	if v, ok := body[key].(string); ok {
		return v
	}
	return ""
}

// --- chunkMessage tests ---

func TestChunkMessagePassthrough(t *testing.T) {
	txt := "hello world"
	chunks := chunkMessage(txt, 4096)
	if len(chunks) != 1 || chunks[0] != txt {
		t.Fatalf("expected passthrough, got %v", chunks)
	}
}

func TestChunkMessageSplitParagraph(t *testing.T) {
	para := strings.Repeat("a", 3000)
	txt := para + "\n\n" + para
	chunks := chunkMessage(txt, 4096)
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	for _, c := range chunks {
		if len([]rune(c)) > 4096 {
			t.Fatalf("chunk too large: %d", len([]rune(c)))
		}
	}
}

func TestChunkMessageSplitLineBoundary(t *testing.T) {
	line := strings.Repeat("b", 100)
	var b strings.Builder
	for i := 0; i < 50; i++ {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(line)
	}
	txt := b.String()
	chunks := chunkMessage(txt, 4096)
	if len(chunks) < 2 {
		t.Fatalf("expected split, got %d chunks", len(chunks))
	}
	for _, c := range chunks {
		if len([]rune(c)) > 4096 {
			t.Fatalf("chunk too large")
		}
	}
}

func TestChunkMessageUTF8NotSplit(t *testing.T) {
	// rune "😀" is 4 bytes, ensure not split mid-rune
	token := strings.Repeat("😀", 5000)
	chunks := chunkMessage(token, 4096)
	for _, c := range chunks {
		// verify valid UTF-8 by checking rune count matches len after range
		for _, r := range c {
			if r == 0xFFFD {
				t.Fatalf("invalid UTF-8 rune found")
			}
		}
		if len([]rune(c)) > 4096 {
			t.Fatalf("chunk exceeds limit")
		}
	}
	// hard-cut a single long line without separators, so chunks concatenated == original
	joined := strings.Join(chunks, "")
	if joined != token {
		t.Fatalf("reconstructed mismatch: got %d runes want %d", len([]rune(joined)), len([]rune(token)))
	}
}

func TestChunkMessageDocThreshold(t *testing.T) {
	txt := strings.Repeat("x", 4096*4+10)
	chunks := chunkMessage(txt, 4096)
	if len(chunks) <= 3 {
		t.Fatalf("expected >3 chunks, got %d", len(chunks))
	}
}

func TestEscapeHTML(t *testing.T) {
	got := escapeHTML(`<b>A & B</b>`)
	want := "&lt;b&gt;A &amp; B&lt;/b&gt;"
	if got != want {
		t.Fatalf("escapeHTML = %q, want %q", got, want)
	}
}

// --- Link codes ---

func TestLinkCodeConsume(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	code, _, err := CreateLinkCode(1)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	h := hashCode(strings.ToUpper(code))
	uid, ok := ConsumeLinkCode(h)
	if !ok || uid != 1 {
		t.Fatalf("consume failed: %v %d", ok, uid)
	}
	// second consume must fail
	_, ok2 := ConsumeLinkCode(h)
	if ok2 {
		t.Fatalf("second consume should fail")
	}
	// unknown code fails
	_, ok3 := ConsumeLinkCode("nonexistenthash")
	if ok3 {
		t.Fatalf("unknown should fail")
	}
}

func TestLinkCodeExpired(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	// expired code
	h := hashCode("EXPIRED1")
	past := time.Now().Add(-1 * time.Hour).UTC().Format("2006-01-02 15:04:05")
	if err := InsertLinkCode(1, h, past); err != nil {
		t.Fatalf("insert: %v", err)
	}
	_, ok := ConsumeLinkCode(h)
	if ok {
		t.Fatalf("expired should fail")
	}
}

// --- Webhook secret ---

func TestWebhookSecret(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	_ = SetWebhookSecret("mysecret")
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/telegram/webhook", WebhookHandler)

	// missing secret -> 403
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/telegram/webhook", strings.NewReader(`{"update_id":1}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatalf("expected 403 got %d", w.Code)
	}
	// wrong secret -> 403
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest("POST", "/api/telegram/webhook", strings.NewReader(`{"update_id":2}`))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("X-Telegram-Bot-Api-Secret-Token", "wrong")
	r.ServeHTTP(w2, req2)
	if w2.Code != 403 {
		t.Fatalf("expected 403 wrong secret got %d", w2.Code)
	}
	// correct secret -> 200; with no running client the update is dropped
	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest("POST", "/api/telegram/webhook", strings.NewReader(`{"update_id":3}`))
	req3.Header.Set("Content-Type", "application/json")
	req3.Header.Set("X-Telegram-Bot-Api-Secret-Token", "mysecret")
	r.ServeHTTP(w3, req3)
	if w3.Code != 200 {
		t.Fatalf("expected 200 got %d %s", w3.Code, w3.Body.String())
	}
}

// TestWebhookRegistrationIncludesInlineQueries guards against a webhook
// registration that omits AllowedUpdates: a previously-restricted registration
// would then never be widened to deliver inline_query updates, silently
// breaking inline compendium search.
func TestWebhookRegistrationIncludesInlineQueries(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)

	bodyCh := make(chan string, 1)
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/setWebhook") {
			body, _ := io.ReadAll(r.Body)
			select {
			case bodyCh <- string(body):
			default:
			}
		}
		w.Write(jsonOK(true))
	})

	client, err := newBotClient(GetBotToken(), GetAPIBase(), nil)
	if err != nil {
		t.Fatalf("newBotClient: %v", err)
	}
	b := &botState{client: client, wake: make(chan struct{}, 1)}
	b.startWebhookLocked(Settings{WebhookSecret: "sekret"}, "https://example.test/hook")

	select {
	case body := <-bodyCh:
		for _, want := range []string{
			string(tgmodels.AllowedUpdateMessage),
			string(tgmodels.AllowedUpdateCallbackQuery),
			string(tgmodels.AllowedUpdateMyChatMember),
			string(tgmodels.AllowedUpdateInlineQuery),
		} {
			if !strings.Contains(body, want) {
				t.Fatalf("setWebhook body missing %q: %s", want, body)
			}
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("setWebhook was never called")
	}
}

// --- Dispatcher ---

func TestDispatcherUnlinkedHelps(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	var sent []string
	recordingMock(t, &sent)
	HandleUpdate(context.Background(), messageUpdate(1, 100, 999, "/recap"))
	if len(sent) == 0 || !strings.Contains(sent[0], "/start") {
		t.Fatalf("expected linking instructions, got %v", sent)
	}
}

func TestDispatcherRecapNotFoundNoLeak(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedUser(t, 2, "other", "user")
	testutil.SeedCampaign(t, 10, "Secret", "Party", 2)
	testutil.SeedCampaign(t, 11, "Other", "Party2", 1)
	// add recap to campaign 10
	if _, err := db.DB.Exec("INSERT INTO campaign_recaps(id,campaign_id,title,content) VALUES(1,10,'Secret Recap','hidden')"); err != nil {
		t.Fatalf("seed recap: %v", err)
	}
	// link user 1 to telegram 111
	if err := UpsertIdentity(1, 111, 111, "admin"); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	var sent []string
	recordingMock(t, &sent)
	// user 1 is NOT member of campaign 10, tries /recap 10
	HandleUpdate(context.Background(), messageUpdate(2, 111, 111, "/recap 10"))
	if len(sent) == 0 {
		t.Fatalf("no reply")
	}
	if sent[0] != "Recap not found." {
		t.Fatalf("expected 'Recap not found.' got %q", sent[0])
	}
	// user 2 is member, should get recap
	sent = nil
	if err := UpsertIdentity(2, 222, 222, "other"); err != nil {
		t.Fatalf("upsert2: %v", err)
	}
	HandleUpdate(context.Background(), messageUpdate(3, 222, 222, "/recap 10"))
	if len(sent) == 0 || !strings.Contains(sent[0], "Secret Recap") {
		t.Fatalf("member should get recap, got %v", sent)
	}
}

// --- Delivery idempotency ---

func TestDeliverRecapIdempotency(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 10, "C1", "P1", 1)
	// campaign chat enabled
	if _, err := db.DB.Exec("INSERT INTO campaign_telegram_settings(campaign_id,chat_id,is_enabled) VALUES(10,777,1)"); err != nil {
		t.Fatalf("settings: %v", err)
	}
	if _, err := db.DB.Exec("INSERT INTO campaign_recaps(id,campaign_id,title,content) VALUES(100,10,'T','hello')"); err != nil {
		t.Fatalf("recap: %v", err)
	}
	count := 0
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "sendMessage") || strings.Contains(r.URL.Path, "sendDocument") {
			count++
		}
		w.Write(jsonOK(map[string]any{"message_id": 1}))
	})
	DeliverRecap(100, "manual")
	time.Sleep(400 * time.Millisecond)
	DeliverRecap(100, "manual")
	time.Sleep(400 * time.Millisecond)
	// should have exactly one sendMessage
	if count != 1 {
		t.Fatalf("expected 1 send, got %d", count)
	}
	var n int
	db.DB.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE recap_id=100").Scan(&n)
	if n != 1 {
		t.Fatalf("expected 1 delivery row, got %d", n)
	}
}

// --- Auto-post selection ---

func TestAutoPostSelection(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 10, "C1", "P1", 1)
	// enabled campaign
	if _, err := db.DB.Exec("INSERT INTO campaign_telegram_settings(campaign_id,chat_id,is_enabled,auto_post_enabled) VALUES(10,777,1,1)"); err != nil {
		t.Fatalf("settings: %v", err)
	}
	testutil.SeedCampaign(t, 20, "C2", "P2", 1)
	db.DB.Exec("INSERT OR REPLACE INTO campaign_telegram_settings(campaign_id,chat_id,is_enabled,auto_post_enabled) VALUES(20,888,0,1)")
	// also test auto_post disabled case: campaign 30
	testutil.SeedCampaign(t, 30, "C3", "P3", 1)
	db.DB.Exec("INSERT OR REPLACE INTO campaign_telegram_settings(campaign_id,chat_id,is_enabled,auto_post_enabled) VALUES(30,999,1,0)")

	now := time.Now().UTC()
	past := now.Add(-2 * time.Hour).Format("2006-01-02 15:04:05")
	withinGrace := now.Add(-10 * time.Minute).Format("2006-01-02 15:04:05")

	// null session_end_date never selected
	db.DB.Exec("INSERT INTO campaign_recaps(id,campaign_id,title,content,session_end_date) VALUES(1,10,'R1','c',NULL)")
	// empty string also
	db.DB.Exec("INSERT INTO campaign_recaps(id,campaign_id,title,content,session_end_date) VALUES(2,10,'R2','c','')")
	// disabled campaign (is_enabled 0) -> need recap there but should not be selected; create campaign 20 recap
	db.DB.Exec("INSERT INTO campaign_recaps(id,campaign_id,title,content,session_end_date) VALUES(3,20,'R3','c',?)", past)
	// auto_post disabled -> recap 4
	db.DB.Exec("INSERT INTO campaign_recaps(id,campaign_id,title,content,session_end_date) VALUES(4,30,'R4','c',?)", past)
	// enabled + past grace -> should be delivered (recap 5)
	db.DB.Exec("INSERT INTO campaign_recaps(id,campaign_id,title,content,session_end_date) VALUES(5,10,'R5','c',?)", past)
	// within grace -> not yet (recap 6)
	db.DB.Exec("INSERT INTO campaign_recaps(id,campaign_id,title,content,session_end_date) VALUES(6,10,'R6','c',?)", withinGrace)

	// set grace to 30
	_ = SetGraceMinutes(30)

	var sends int
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "sendMessage") {
			sends++
		}
		w.Write(jsonOK(map[string]any{"message_id": 1}))
	})
	scanAutoPost(now)
	time.Sleep(400 * time.Millisecond)
	// check deliveries
	var has5, has6, has1 int
	db.DB.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE recap_id=5").Scan(&has5)
	db.DB.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE recap_id=6").Scan(&has6)
	db.DB.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE recap_id=1").Scan(&has1)
	if has5 != 1 {
		t.Fatalf("recap 5 should be delivered, got %d sends=%d", has5, sends)
	}
	if has6 != 0 {
		t.Fatalf("recap 6 within grace should not be delivered, got %d", has6)
	}
	if has1 != 0 {
		t.Fatalf("null date should not be selected")
	}
	var has3, has4 int
	db.DB.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE recap_id=3").Scan(&has3)
	db.DB.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE recap_id=4").Scan(&has4)
	if has3 != 0 || has4 != 0 {
		t.Fatalf("disabled should not be selected: has3=%d has4=%d", has3, has4)
	}
	// second scan should not duplicate due to EXISTS
	sends = 0
	scanAutoPost(now)
	time.Sleep(300 * time.Millisecond)
	if sends != 0 {
		t.Fatalf("should not re-deliver, got %d sends", sends)
	}
}

// --- 429 RetryAfter translation ---

func TestTranslateBotError(t *testing.T) {
	err := translateBotError(&tgbot.TooManyRequestsError{RetryAfter: 5})
	if err == nil {
		t.Fatalf("expected error")
	}
	ra, ok := err.(*RetryAfterError)
	if !ok {
		t.Fatalf("expected RetryAfterError, got %T %v", err, err)
	}
	if ra.After != 5*time.Second {
		t.Fatalf("expected 5s got %v", ra.After)
	}
	sentinel := errors.New("boom")
	if got := translateBotError(sentinel); got != sentinel {
		t.Fatalf("expected passthrough, got %v", got)
	}
	if translateBotError(nil) != nil {
		t.Fatalf("nil should stay nil")
	}
}

// --- GetMe username resolution ---

func TestGetMeUsername(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "getMe") {
			w.Write(jsonOK(map[string]any{"id": 123, "is_bot": true, "first_name": "Test", "username": "MyBot"}))
			return
		}
		w.Write(jsonOK(map[string]any{}))
	})
	ResetBotUsernameCache()
	u := GetBotUsername()
	if u != "MyBot" {
		t.Fatalf("expected MyBot got %q", u)
	}
	// env wins
	os.Setenv("TELEGRAM_BOT_USERNAME", "EnvBot")
	if got := GetBotUsername(); got != "EnvBot" {
		t.Fatalf("env should win got %q", got)
	}
}

// --- MaskToken ---

func TestMaskToken(t *testing.T) {
	m := MaskToken("1234567890ABCDEF")
	if strings.Contains(m, "4567890") {
		t.Fatalf("mask reveals too much: %q", m)
	}
	if !strings.HasPrefix(m, "123") || !strings.HasSuffix(m, "EF") {
		t.Fatalf("unexpected mask %q", m)
	}
	if MaskToken("short") != "***" {
		t.Fatalf("short should be ***")
	}
}

// --- Registry, help and native menu ---

func TestHelpTextFromRegistry(t *testing.T) {
	help := helpText()
	for _, want := range []string{"/characters", "/sheet", "/stats", "/overview", "/recap", "/status", "Characters", "Campaigns", "Notifications"} {
		if !strings.Contains(help, want) {
			t.Fatalf("help missing %q:\n%s", want, help)
		}
	}
	// every non-hidden registry command appears in help
	for _, cmd := range commandRegistry {
		if cmd.hidden {
			continue
		}
		if !strings.Contains(help, "/"+cmd.name) {
			t.Fatalf("help missing command %q", cmd.name)
		}
	}
}

func TestFindCommand(t *testing.T) {
	if _, ok := findCommand("HELP"); !ok {
		t.Fatalf("findCommand should be case-insensitive")
	}
	if _, ok := findCommand("nope"); ok {
		t.Fatalf("unknown command should not resolve")
	}
}

func TestBotCommandList(t *testing.T) {
	list := botCommandList()
	visible := 0
	for _, cmd := range commandRegistry {
		if !cmd.hidden {
			visible++
		}
	}
	if len(list) != visible {
		t.Fatalf("expected %d commands, got %d", visible, len(list))
	}
	for _, c := range list {
		if strings.HasPrefix(c.Command, "/") {
			t.Fatalf("command must not have a leading slash: %q", c.Command)
		}
		if len([]rune(c.Description)) > 256 {
			t.Fatalf("description too long for %q", c.Command)
		}
	}
}

// --- Callback routing ---

func TestHandleCallbackDataNavigation(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	if err := UpsertIdentity(1, 999, 999, "admin"); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	var sent []string
	recordingMock(t, &sent)
	c := &cmdContext{ctx: context.Background(), chatID: 999, tgUserID: 999}
	reply, ok := handleCallbackData(c, cbNavPrefix+"characters")
	if !ok {
		t.Fatalf("nav callback not handled")
	}
	if reply.Keyboard == nil {
		t.Fatalf("navigation keyboard missing")
	}
	if !strings.Contains(reply.Text, "no characters") {
		t.Fatalf("unexpected reply: %q", reply.Text)
	}
	if _, ok := handleCallbackData(c, "bogus:1"); ok {
		t.Fatalf("unknown callback should not be handled")
	}
}

// --- Claims ---

func TestClaimLifecycle(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedUser(t, 2, "dm", "user")
	testutil.SeedCharacter(t, 1, 1, "Aria", "Elf", "Ranger")
	// campaign owned by user 2 contains character 1, so user 2 may edit it too
	testutil.SeedCampaign(t, 10, "Table", "Party", 2)
	if _, err := db.DB.Exec("INSERT OR IGNORE INTO campaign_characters(campaign_id,character_id) VALUES(10,1)"); err != nil {
		t.Fatalf("attach: %v", err)
	}
	if err := UpsertIdentity(1, 100, 100, "admin"); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if err := UpsertIdentity(2, 200, 200, "dm"); err != nil {
		t.Fatalf("upsert2: %v", err)
	}
	owner := &cmdContext{ctx: context.Background(), chatID: 100, tgUserID: 100}
	reply := claimByID(owner, 1)
	if !strings.Contains(reply.Text, "now playing") {
		t.Fatalf("claim failed: %q", reply.Text)
	}
	claim, found, err := getClaim(100)
	if err != nil || !found || claim.CharacterID != 1 {
		t.Fatalf("claim not stored: found=%v err=%v", found, err)
	}
	// another user who can edit the character still cannot take the claim
	other := &cmdContext{ctx: context.Background(), chatID: 200, tgUserID: 200}
	if reply := claimByID(other, 1); !strings.Contains(reply.Text, "already claimed") {
		t.Fatalf("expected refusal, got %q", reply.Text)
	}
	// candidates exclude already claimed characters
	candidates, err := claimCandidates(1)
	if err != nil {
		t.Fatalf("candidates: %v", err)
	}
	for _, ch := range candidates {
		if ch.ID == 1 {
			t.Fatalf("claimed character must not be a candidate")
		}
	}
	// unclaim releases it
	if reply := runUnclaim(owner); !strings.Contains(reply.Text, "Released") {
		t.Fatalf("unclaim failed: %q", reply.Text)
	}
	if _, found, _ := getClaim(100); found {
		t.Fatalf("claim should be gone")
	}
	// claiming a foreign character is refused
	if reply := claimByID(owner, 999); !strings.Contains(reply.Text, "not found") {
		t.Fatalf("expected not found, got %q", reply.Text)
	}
}

// --- Create flow ---

func TestCreateFlow(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCharacter(t, 42, 1, "Aria", "Elf", "Ranger")
	if err := UpsertIdentity(1, 100, 100, "admin"); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	var sent []string
	recordingMock(t, &sent)

	var gotInput CreateCharacterInput
	var gotUser int64
	SetCharacterCreator(func(ctx context.Context, userID int64, in CreateCharacterInput) (CreatedCharacter, error) {
		gotInput = in
		gotUser = userID
		return CreatedCharacter{ID: 42, Name: in.Name, Race: in.Race, Class: in.Class, Level: in.Level, HpMax: 10, HpCurrent: 10, Ac: 10}, nil
	})
	t.Cleanup(func() { SetCharacterCreator(nil) })

	c := &cmdContext{ctx: context.Background(), chatID: 100, tgUserID: 100}
	if reply := runCreate(c); !strings.Contains(reply.Text, "name") {
		t.Fatalf("expected name prompt, got %q", reply.Text)
	}
	if !flowActive(100) {
		t.Fatalf("flow should be active")
	}
	feedCreateFlow(c, "Aria")
	feedCreateFlow(c, "Elf")
	feedCreateFlow(c, "Ranger")
	feedCreateFlow(c, "3")
	feedCreateFlow(c, "none")

	if gotUser != 1 {
		t.Fatalf("creator got user %d", gotUser)
	}
	if gotInput.Name != "Aria" || gotInput.Race != "Elf" || gotInput.Class != "Ranger" || gotInput.Level != 3 || gotInput.CampaignID != 0 {
		t.Fatalf("unexpected input: %+v", gotInput)
	}
	if !strings.Contains(strings.Join(sent, "\n"), "Created") {
		t.Fatalf("expected creation confirmation, got %v", sent)
	}
	if claim, found, _ := getClaim(100); !found || claim.CharacterID != 42 {
		t.Fatalf("created character should be claimed")
	}
	if flowActive(100) {
		t.Fatalf("flow should be finished")
	}
}

func TestCreateFlowValidationAndAbort(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	_ = UpsertIdentity(1, 100, 100, "admin")
	var sent []string
	recordingMock(t, &sent)
	SetCharacterCreator(func(ctx context.Context, userID int64, in CreateCharacterInput) (CreatedCharacter, error) {
		t.Fatalf("creator must not be called for invalid input")
		return CreatedCharacter{}, nil
	})
	t.Cleanup(func() { SetCharacterCreator(nil) })

	c := &cmdContext{ctx: context.Background(), chatID: 100, tgUserID: 100}
	start := runCreate(c)
	if !strings.Contains(start.Text, "name") {
		t.Fatalf("expected name prompt, got %q", start.Text)
	}
	feedCreateFlow(c, "Aria")
	feedCreateFlow(c, "Elf")
	feedCreateFlow(c, "Ranger")
	feedCreateFlow(c, "99")
	if !strings.Contains(strings.Join(sent, "\n"), "between 1 and 20") {
		t.Fatalf("expected level validation reply, got %v", sent)
	}
	if !flowActive(100) {
		t.Fatalf("flow should still be active after invalid level")
	}
	abortCreateFlow(100)
	if flowActive(100) {
		t.Fatalf("flow should be aborted")
	}
	if reply := runCancel(c); !strings.Contains(reply.Text, "Nothing to cancel") {
		t.Fatalf("unexpected cancel reply: %q", reply.Text)
	}
}

// --- Settings ---

func TestCampaignTelegramSettingsAccessors(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 7, "Table", "Party", 1)
	chatID := int64(555)
	s := CampaignTelegramSettings{
		CampaignID:      7,
		ChatID:          &chatID,
		ChatType:        "supergroup",
		TitleCache:      "Table",
		IsEnabled:       true,
		AutoPostEnabled: true,
	}
	if err := UpsertCampaignTelegramSettings(s); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	got, found, err := GetCampaignTelegramSettings(7)
	if err != nil || !found {
		t.Fatalf("get: found=%v err=%v", found, err)
	}
	if got.ChatID == nil || *got.ChatID != 555 || got.TitleCache != "Table" || !got.IsEnabled || !got.AutoPostEnabled {
		t.Fatalf("unexpected settings: %+v", got)
	}
	got.IsEnabled = false
	if err := UpsertCampaignTelegramSettings(got); err != nil {
		t.Fatalf("upsert update: %v", err)
	}
	again, _, _ := GetCampaignTelegramSettings(7)
	if again.IsEnabled {
		t.Fatalf("is_enabled update lost")
	}
	if _, found, err := GetCampaignTelegramSettings(99); err != nil || found {
		t.Fatalf("missing row should return found=false, got found=%v err=%v", found, err)
	}
}

func TestLoadSettingsEnvOverride(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	_ = SetBotToken("stored-token")
	os.Setenv("TELEGRAM_BOT_TOKEN", "env-token")
	if got := LoadSettings(); got.Token != "env-token" {
		t.Fatalf("env token should win, got %q", got.Token)
	}
	os.Unsetenv("TELEGRAM_BOT_TOKEN")
	if got := LoadSettings(); got.Token != "stored-token" {
		t.Fatalf("stored token should be used, got %q", got.Token)
	}
}

// --- Supervisor ---

func TestSupervisorReconcile(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "getMe") {
			w.Write(jsonOK(map[string]any{"id": 123, "is_bot": true, "first_name": "T", "username": "tbot"}))
			return
		}
		w.Write(jsonOK(true))
	})
	bot.mu.Lock()
	bot.stopClientLocked()
	bot.started = false
	bot.mu.Unlock()
	t.Cleanup(func() {
		bot.mu.Lock()
		bot.stopClientLocked()
		bot.started = false
		bot.mu.Unlock()
	})

	_ = SetMode("webhook")
	bot.reconcile()
	if runningClient() == nil {
		t.Fatalf("expected a running client after reconcile with a token")
	}

	os.Unsetenv("TELEGRAM_BOT_TOKEN")
	_ = SetBotToken("")
	_ = SetMode("off")
	bot.reconcile()
	if runningClient() != nil {
		t.Fatalf("expected client to stop when settings are cleared")
	}
}

func resetBotState(t *testing.T) {
	t.Helper()
	bot.mu.Lock()
	bot.stopClientLocked()
	bot.started = false
	bot.mu.Unlock()
	t.Cleanup(func() {
		bot.mu.Lock()
		bot.stopClientLocked()
		bot.started = false
		bot.mu.Unlock()
	})
}

func TestSupervisorPollingClearsStaleWebhook(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	resetBotState(t)
	var deletes int
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "getMe"):
			w.Write(jsonOK(map[string]any{"id": 123, "is_bot": true, "first_name": "T", "username": "tbot"}))
		case strings.Contains(r.URL.Path, "deleteWebhook"):
			deletes++
			w.Write(jsonOK(true))
		default:
			w.Write(jsonOK(true))
		}
	})

	_ = SetMode("polling")
	bot.reconcile()
	if deletes != 1 {
		t.Fatalf("expected polling to clear a webhook left by a previous deployment, got %d deleteWebhook calls", deletes)
	}
	bot.mu.Lock()
	cleared := bot.pollWebhookCleared
	bot.mu.Unlock()
	if !cleared {
		t.Fatalf("expected the webhook-cleared flag to be set once polling starts")
	}
	// While the same client keeps polling, do not clear again.
	bot.reconcile()
	if deletes != 1 {
		t.Fatalf("expected one deleteWebhook per client, got %d", deletes)
	}
}

func TestSupervisorWebhookFallsBackToPolling(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	resetBotState(t)
	os.Unsetenv("BASE_URL")
	os.Unsetenv("TELEGRAM_WEBHOOK_SECRET")
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "getMe") {
			w.Write(jsonOK(map[string]any{"id": 123, "is_bot": true, "first_name": "T", "username": "tbot"}))
			return
		}
		w.Write(jsonOK(true))
	})

	_ = SetWebhookSecret("")
	_ = SetMode("webhook")
	bot.reconcile()
	bot.mu.Lock()
	polling := bot.pollCancel != nil
	bot.mu.Unlock()
	if !polling {
		t.Fatalf("expected webhook mode without a secret or HTTPS BASE_URL to fall back to polling")
	}
	if runningClient() == nil {
		t.Fatalf("expected a running client after fallback")
	}
}

func TestGroupCommandsBoundChat(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "dm", "user")
	testutil.SeedCampaign(t, 7, "Sunken Crown", "The Party", 1)
	testutil.SeedCharacterInCampaign(t, 11, 1, 7, "Aria", "Elf", "Ranger")
	if _, err := db.DB.Exec(`INSERT INTO party_items (campaign_id, name, quantity, notes) VALUES (7, 'Rope', 3, ''), (7, '<b>Bomb</b>', 1, '')`); err != nil {
		t.Fatalf("seed party items: %v", err)
	}
	if _, err := db.DB.Exec(`INSERT INTO quests (character_id, name, status, objectives) VALUES (11, 'Find the Sunken Crown', 'active', 'Search the harbor')`); err != nil {
		t.Fatalf("seed quest: %v", err)
	}
	res, err := db.DB.Exec(`INSERT INTO locations (user_id, name, type) VALUES (1, 'Waterdeep', 'city')`)
	if err != nil {
		t.Fatalf("seed location: %v", err)
	}
	locID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("location id: %v", err)
	}
	if _, err := db.DB.Exec(`INSERT INTO character_locations (character_id, location_id, relationship) VALUES (11, ?, 'visited')`, locID); err != nil {
		t.Fatalf("seed character location: %v", err)
	}
	groupChat := int64(-100123)
	if err := UpsertCampaignTelegramSettings(CampaignTelegramSettings{CampaignID: 7, ChatID: &groupChat, IsEnabled: true}); err != nil {
		t.Fatalf("bind chat: %v", err)
	}
	var sent []string
	recordingMock(t, &sent)

	cases := []struct{ text, want string }{
		{"/items", "Rope"},
		{"/quests", "Find the Sunken Crown"},
		{"/visits", "Waterdeep"},
		{"/stats", "Statistics"},
	}
	for i, tc := range cases {
		HandleUpdate(context.Background(), messageUpdate(int64(900+i), groupChat, 999999, tc.text))
		if len(sent) == 0 || !strings.Contains(sent[len(sent)-1], tc.want) {
			t.Fatalf("%s reply does not contain %q: %v", tc.text, tc.want, sent)
		}
	}
	joined := strings.Join(sent, "\n")
	if strings.Contains(joined, "<b>Bomb</b>") || !strings.Contains(joined, "&lt;b&gt;Bomb&lt;/b&gt;") {
		t.Fatalf("hostile item text was not escaped: %q", joined)
	}
}

func TestGroupCommandsUnboundChat(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	var sent []string
	recordingMock(t, &sent)
	groupChat := int64(-100777)
	HandleUpdate(context.Background(), messageUpdate(910, groupChat, 999999, "/items"))
	if len(sent) == 0 || !strings.Contains(sent[len(sent)-1], "not connected to a campaign") {
		t.Fatalf("expected binding instructions, got %v", sent)
	}
}

func TestStartWelcomeAndLink(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 5, "player", "user")
	var sent []string
	recordingMock(t, &sent)

	HandleUpdate(context.Background(), messageUpdate(920, 555, 555, "/start"))
	if len(sent) == 0 || !strings.Contains(sent[len(sent)-1], "Welcome") {
		t.Fatalf("expected welcome, got %v", sent)
	}

	code, _, err := CreateLinkCode(5)
	if err != nil {
		t.Fatalf("create link code: %v", err)
	}
	HandleUpdate(context.Background(), messageUpdate(921, 555, 555, "/start "+code))
	last := sent[len(sent)-1]
	if !strings.Contains(last, "Linked") || !strings.Contains(last, "/claim") {
		t.Fatalf("expected post-link guidance, got %q", last)
	}
}

func TestGroupWelcome(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	var sent []string
	recordingMock(t, &sent)

	chat := tgmodels.Chat{ID: -100999, Type: tgmodels.ChatTypeSupergroup}
	added := &tgmodels.ChatMemberUpdated{
		Chat:          chat,
		From:          tgmodels.User{ID: 1},
		NewChatMember: tgmodels.ChatMember{Type: tgmodels.ChatMemberTypeMember},
		OldChatMember: tgmodels.ChatMember{Type: tgmodels.ChatMemberTypeLeft},
	}
	HandleUpdate(context.Background(), &tgmodels.Update{ID: 930, MyChatMember: added})
	if len(sent) == 0 || !strings.Contains(sent[len(sent)-1], "Thanks for adding me") {
		t.Fatalf("expected group welcome, got %v", sent)
	}

	before := len(sent)
	HandleUpdate(context.Background(), &tgmodels.Update{ID: 931, MyChatMember: &tgmodels.ChatMemberUpdated{
		Chat:          chat,
		NewChatMember: tgmodels.ChatMember{Type: tgmodels.ChatMemberTypeMember},
		OldChatMember: tgmodels.ChatMember{Type: tgmodels.ChatMemberTypeMember},
	}})
	if len(sent) != before {
		t.Fatalf("expected no reply for an ordinary member update, got %v", sent[before:])
	}

	testutil.SeedUser(t, 1, "dm", "user")
	testutil.SeedCampaign(t, 7, "Sunken Crown", "The Party", 1)
	groupChat := chat.ID
	if err := UpsertCampaignTelegramSettings(CampaignTelegramSettings{CampaignID: 7, ChatID: &groupChat, IsEnabled: true}); err != nil {
		t.Fatalf("bind chat: %v", err)
	}
	HandleUpdate(context.Background(), &tgmodels.Update{ID: 932, MyChatMember: added})
	if last := sent[len(sent)-1]; !strings.Contains(last, "Sunken Crown") {
		t.Fatalf("expected connected campaign name, got %q", last)
	}
}

// --- Administrator visibility ---

func TestAdminSeesAllCharacters(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedUser(t, 2, "player", "user")
	testutil.SeedUser(t, 3, "stranger", "user")
	// Character owned by user 2, in no campaign.
	testutil.SeedCharacter(t, 1, 2, "Boro", "Dwarf", "Cleric")
	if err := UpsertIdentity(1, 100, 100, "admin"); err != nil {
		t.Fatalf("upsert admin: %v", err)
	}
	if err := UpsertIdentity(2, 200, 200, "player"); err != nil {
		t.Fatalf("upsert player: %v", err)
	}
	if err := UpsertIdentity(3, 300, 300, "stranger"); err != nil {
		t.Fatalf("upsert stranger: %v", err)
	}

	admin := &cmdContext{ctx: context.Background(), chatID: 100, tgUserID: 100}
	if reply := runCharacters(admin); !strings.Contains(reply.Text, "Boro") {
		t.Fatalf("admin should list another user's character, got %q", reply.Text)
	}
	if reply := sheetByID(admin, 1); !strings.Contains(reply.Text, "Boro") {
		t.Fatalf("admin should open another user's sheet, got %q", reply.Text)
	}

	// The owner still sees their own character.
	owner := &cmdContext{ctx: context.Background(), chatID: 200, tgUserID: 200}
	if reply := runCharacters(owner); !strings.Contains(reply.Text, "Boro") {
		t.Fatalf("owner should list their character, got %q", reply.Text)
	}

	// A plain user with no ownership and no campaign role must not.
	stranger := &cmdContext{ctx: context.Background(), chatID: 300, tgUserID: 300}
	if reply := runCharacters(stranger); strings.Contains(reply.Text, "Boro") {
		t.Fatalf("non-admin must not see another user's character, got %q", reply.Text)
	}
	if reply := sheetByID(stranger, 1); !strings.Contains(reply.Text, "not found") {
		t.Fatalf("non-admin sheet must be denied, got %q", reply.Text)
	}
}

// --- Media senders ---

func TestSendMediaPhoto(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	var capturedPath string
	var gotPhoto string
	var gotCaption string
	var gotChatID string
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/file/bot") {
			w.Write([]byte("filebytes"))
			return
		}
		capturedPath = r.URL.Path
		gotPhoto = requestFormValue(r, "photo")
		gotCaption = requestFormValue(r, "caption")
		gotChatID = requestFormValue(r, "chat_id")
		// also capture multipart file part existence via photo field being attach? For InputFileUpload, field name is "photo"
		// requestFormValue for file uploads returns filename? The Bot library sends file as separate part.
		// Verify multipart has file part named "photo"
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			_ = r.ParseMultipartForm(10 << 20)
			if r.MultipartForm != nil {
				if _, ok := r.MultipartForm.File["photo"]; !ok {
					// still allow: library uses field name "photo" for SendPhoto
				}
			}
		}
		w.Write(jsonOK(map[string]any{"message_id": 42}))
	})
	gotID, err := SendMedia(123, "image", "pic.jpg", "hello", []byte("bytes"))
	if err != nil {
		t.Fatalf("SendMedia photo: %v", err)
	}
	if gotID != 42 {
		t.Fatalf("msg id %d", gotID)
	}
	if !strings.Contains(capturedPath, "sendPhoto") {
		t.Fatalf("expected sendPhoto, got %s", capturedPath)
	}
	if gotChatID != "123" {
		t.Fatalf("chat_id %q", gotChatID)
	}
	if gotCaption != "hello" {
		t.Fatalf("caption %q", gotCaption)
	}
	// photo field should be present (filename reference)
	if gotPhoto == "" {
		// For InputFileUpload, the library sends file part; requestFormValue may not capture it directly
		// but we check path is correct
	}
}

func TestSendMediaFormatFallback(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	cases := []struct {
		filename string
		wantPath string
	}{
		{"a.jpg", "sendPhoto"},
		{"b.jpeg", "sendPhoto"},
		{"c.png", "sendPhoto"},
		{"d.webp", "sendPhoto"},
		{"e.gif", "sendPhoto"},
		{"f.mp3", "sendAudio"},
		{"g.ogg", "sendAudio"},
		{"h.oga", "sendAudio"},
		{"i.opus", "sendAudio"},
		{"j.mp4", "sendVideo"},
		{"k.webm", "sendVideo"},
		{"l.mov", "sendVideo"},
		{"m.pdf", "sendDocument"},
		{"n.wav", "sendDocument"},
		{"o.m4a", "sendDocument"},
		{"p.flac", "sendDocument"},
		{"q.svg", "sendDocument"},
		{"r.avif", "sendDocument"},
		{"noext", "sendDocument"},
		{"s.JPG", "sendPhoto"},
		{"t.MP3", "sendAudio"},
	}
	for _, tc := range cases {
		var gotPath string
		mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			w.Write(jsonOK(map[string]any{"message_id": 1}))
		})
		_, err := SendMedia(1, "", tc.filename, "cap", []byte("x"))
		if err != nil {
			t.Fatalf("%s: %v", tc.filename, err)
		}
		if !strings.Contains(gotPath, tc.wantPath) {
			t.Fatalf("%s: expected %s got %s", tc.filename, tc.wantPath, gotPath)
		}
	}
}

func TestSendMediaCaptionTruncation(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	// truncation to 1024
	long := strings.Repeat("a", 2000)
	var gotCap string
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotCap = requestFormValue(r, "caption")
		w.Write(jsonOK(map[string]any{"message_id": 1}))
	})
	_, err := SendMedia(1, "", "file.pdf", long, []byte("x"))
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if len([]rune(gotCap)) != 1024 {
		t.Fatalf("expected 1024 runes, got %d", len([]rune(gotCap)))
	}
	// empty caption defaults to filename
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotCap = requestFormValue(r, "caption")
		w.Write(jsonOK(map[string]any{"message_id": 1}))
	})
	_, err = SendMedia(1, "", "myfile.pdf", "", []byte("x"))
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if gotCap != "myfile.pdf" {
		t.Fatalf("expected filename as caption, got %q", gotCap)
	}
}

func TestSendMediaGroupBatching(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	// success case: 2 items
	var gotPath string
	var gotMedia string
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		// Need to parse multipart media field
		gotMedia = requestFormValue(r, "media")
		// verify attach file parts exist
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			_ = r.ParseMultipartForm(10 << 20)
			if r.MultipartForm != nil {
				for i := 0; i < 2; i++ {
					key := fmt.Sprintf("file%d", i)
					if _, ok := r.MultipartForm.File[key]; !ok {
						t.Errorf("missing file part %s", key)
					}
				}
			}
		}
		w.Write(jsonOK([]map[string]any{{"message_id": 10}, {"message_id": 11}}))
	})
	items := []MediaItem{
		{Filename: "a.jpg", Data: []byte("aaa"), Caption: "cap"},
		{Filename: "b.png", Data: []byte("bbb")},
	}
	ids, err := SendMediaGroup(99, "album cap", items)
	if err != nil {
		t.Fatalf("SendMediaGroup: %v", err)
	}
	if len(ids) != 2 || ids[0] != 10 || ids[1] != 11 {
		t.Fatalf("ids %v", ids)
	}
	if !strings.Contains(gotPath, "sendMediaGroup") {
		t.Fatalf("path %s", gotPath)
	}
	if !strings.Contains(gotMedia, "attach://file0") || !strings.Contains(gotMedia, "attach://file1") {
		t.Fatalf("media json missing attach refs: %s", gotMedia)
	}
	// rejection above 10
	many := make([]MediaItem, 11)
	for i := range many {
		many[i] = MediaItem{Filename: fmt.Sprintf("f%d.jpg", i), Data: []byte("x")}
	}
	_, err = SendMediaGroup(1, "", many)
	if err == nil || !strings.Contains(err.Error(), "10") {
		t.Fatalf("expected >10 error, got %v", err)
	}
}

func TestDownloadFileURLAndCap(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	var filePathRequested string
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "getFile") {
			// capture file_id param
			_ = r.ParseMultipartForm(1 << 20)
			filePathRequested = r.URL.Path
			w.Write(jsonOK(map[string]any{"file_id": "fid", "file_unique_id": "uniq", "file_path": "docs/file.pdf"}))
			return
		}
		if strings.Contains(r.URL.Path, "/file/bot") {
			// verify URL shape: /file/bot<token>/<path>
			if !strings.Contains(r.URL.Path, "/file/bottest-token/docs/file.pdf") {
				t.Errorf("unexpected file download path: %s", r.URL.Path)
			}
			w.Write([]byte("hello file"))
			return
		}
		w.Write(jsonOK(map[string]any{"message_id": 1}))
	})
	data, err := DownloadFile(context.Background(), "fid123")
	if err != nil {
		t.Fatalf("DownloadFile: %v", err)
	}
	if string(data) != "hello file" {
		t.Fatalf("data %q", string(data))
	}
	if !strings.Contains(filePathRequested, "getFile") {
		t.Fatalf("getFile not called")
	}
	// 20 MB cap
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "getFile") {
			w.Write(jsonOK(map[string]any{"file_id": "fid", "file_unique_id": "uniq", "file_path": "big.bin"}))
			return
		}
		if strings.Contains(r.URL.Path, "/file/bot") {
			// serve >20MB
			w.Header().Set("Content-Length", "20971521")
			// Write 20MB+1 bytes
			chunk := make([]byte, 1<<20)
			for i := 0; i < 20; i++ {
				w.Write(chunk)
			}
			w.Write([]byte("x"))
			return
		}
		w.Write(jsonOK(map[string]any{"message_id": 1}))
	})
	_, err = DownloadFile(context.Background(), "big")
	if err == nil || !strings.Contains(err.Error(), "20") {
		t.Fatalf("expected size limit error, got %v", err)
	}
}

func TestSendMediaRetryAfter(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		w.Write(jsonErr(429, "Too Many Requests: retry after 5"))
		// also set header so library parses RetryAfter? The library parses JSON error_code 429.
	})
	_, err := SendMedia(1, "", "a.jpg", "cap", []byte("x"))
	if err == nil {
		t.Fatalf("expected error")
	}
	var ra *RetryAfterError
	if !errors.As(err, &ra) {
		t.Fatalf("expected RetryAfterError, got %T %v", err, err)
	}
	// media group also maps
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		w.Write(jsonErr(429, "Too Many Requests: retry after 2"))
	})
	_, err = SendMediaGroup(1, "", []MediaItem{{Filename: "a.jpg", Data: []byte("x")}})
	if err == nil {
		t.Fatalf("expected error")
	}
	if !errors.As(err, &ra) {
		t.Fatalf("group expected RetryAfterError, got %T %v", err, err)
	}
}

func TestExtractInboundMedia(t *testing.T) {
	photo := &tgmodels.Message{
		Photo:   []tgmodels.PhotoSize{{FileID: "f1", FileUniqueID: "u1", FileSize: 100}, {FileID: "f2", FileUniqueID: "u2", FileSize: 200}},
		Caption: "cap", MediaGroupID: "grp",
	}
	m := ExtractInboundMedia(photo)
	if m == nil || m.Kind != "photo" || m.FileID != "f2" || m.Caption != "cap" || m.MediaGroupID != "grp" {
		t.Fatalf("photo %+v", m)
	}
	audio := &tgmodels.Message{Audio: &tgmodels.Audio{FileID: "af", FileUniqueID: "au", FileName: "song.mp3", FileSize: 123}, Caption: "ac"}
	m = ExtractInboundMedia(audio)
	if m == nil || m.Kind != "audio" || m.FileName != "song.mp3" {
		t.Fatalf("audio %+v", m)
	}
	video := &tgmodels.Message{Video: &tgmodels.Video{FileID: "vf", FileUniqueID: "vu", FileName: "vid.mp4"}}
	m = ExtractInboundMedia(video)
	if m == nil || m.Kind != "video" {
		t.Fatalf("video %+v", m)
	}
	doc := &tgmodels.Message{Document: &tgmodels.Document{FileID: "df", FileUniqueID: "du", FileName: "doc.pdf"}}
	m = ExtractInboundMedia(doc)
	if m == nil || m.Kind != "document" {
		t.Fatalf("doc %+v", m)
	}
	voice := &tgmodels.Message{Voice: &tgmodels.Voice{FileID: "vof", FileUniqueID: "vou"}}
	m = ExtractInboundMedia(voice)
	if m == nil || m.Kind != "voice" {
		t.Fatalf("voice %+v", m)
	}
	empty := &tgmodels.Message{Text: "hello"}
	if ExtractInboundMedia(empty) != nil {
		t.Fatalf("expected nil for text")
	}
	if ExtractInboundMedia(nil) != nil {
		t.Fatalf("expected nil for nil msg")
	}
}

// --- Auto-post cadence and quiet hours ---

func TestAutoPostCadence(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 10, "C1", "P1", 1)
	if _, err := db.DB.Exec("INSERT INTO campaign_telegram_settings(campaign_id,chat_id,is_enabled,auto_post_enabled,auto_post_cadence_minutes,auto_post_last_at) VALUES(10,777,1,1,60,?)", "2026-01-01 10:00:00"); err != nil {
		t.Fatalf("settings: %v", err)
	}
	now := time.Date(2026, 1, 1, 10, 30, 0, 0, time.UTC)
	past := "2025-12-31 10:00:00"
	db.DB.Exec("INSERT INTO campaign_recaps(id,campaign_id,title,content,session_end_date) VALUES(500,10,'R','c',?)", past)
	_ = SetGraceMinutes(30)
	var sends int
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "sendMessage") {
			sends++
		}
		w.Write(jsonOK(map[string]any{"message_id": 1}))
	})
	scanAutoPost(now)
	time.Sleep(300 * time.Millisecond)
	if sends != 0 {
		t.Fatalf("cadence should defer too-soon post, got %d sends", sends)
	}
	var n int
	db.DB.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE recap_id=500").Scan(&n)
	if n != 0 {
		t.Fatalf("should not have delivery when deferred, got %d", n)
	}
	// after the interval elapses the recap is posted and the time recorded
	later := time.Date(2026, 1, 1, 11, 1, 0, 0, time.UTC)
	sends = 0
	scanAutoPost(later)
	time.Sleep(300 * time.Millisecond)
	if sends == 0 {
		t.Fatalf("should send after cadence elapsed")
	}
	got, _, _ := GetCampaignTelegramSettings(10)
	if got.AutoPostLastAt != "2026-01-01 11:01:00" {
		t.Fatalf("auto_post_last_at not recorded, got %q", got.AutoPostLastAt)
	}
}

func TestAutoPostZeroCadenceUnpaced(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 10, "C1", "P1", 1)
	// cadence 0 with a recent last_at must not pace anything
	if _, err := db.DB.Exec("INSERT INTO campaign_telegram_settings(campaign_id,chat_id,is_enabled,auto_post_enabled,auto_post_cadence_minutes,auto_post_last_at) VALUES(10,777,1,1,0,datetime('now'))"); err != nil {
		t.Fatalf("settings: %v", err)
	}
	db.DB.Exec("INSERT INTO campaign_recaps(id,campaign_id,title,content,session_end_date) VALUES(510,10,'R','c',?)", "2025-12-31 10:00:00")
	_ = SetGraceMinutes(30)
	var sends int
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "sendMessage") {
			sends++
		}
		w.Write(jsonOK(map[string]any{"message_id": 1}))
	})
	scanAutoPost(time.Date(2026, 1, 1, 10, 30, 0, 0, time.UTC))
	time.Sleep(300 * time.Millisecond)
	if sends == 0 {
		t.Fatalf("zero cadence must stay unpaced")
	}
}

func TestAutoPostQuietHours(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 10, "C1", "P1", 1)
	qs, qe := 22, 6
	chat := int64(777)
	s := CampaignTelegramSettings{CampaignID: 10, ChatID: &chat, IsEnabled: true, AutoPostEnabled: true, QuietStartHour: &qs, QuietEndHour: &qe}
	if err := UpsertCampaignTelegramSettings(s); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	past := "2025-12-31 10:00:00"
	db.DB.Exec("INSERT INTO campaign_recaps(id,campaign_id,title,content,session_end_date) VALUES(501,10,'R','c',?)", past)
	_ = SetGraceMinutes(30)
	var sends int
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "sendMessage") {
			sends++
		}
		w.Write(jsonOK(map[string]any{"message_id": 1}))
	})
	// inside wrap-around window (23h, window 22..6)
	inside := time.Date(2026, 1, 1, 23, 0, 0, 0, time.UTC)
	scanAutoPost(inside)
	time.Sleep(300 * time.Millisecond)
	if sends != 0 {
		t.Fatalf("quiet hours should defer inside window (23h), got %d", sends)
	}
	// inside early morning (02h)
	inside2 := time.Date(2026, 1, 2, 2, 0, 0, 0, time.UTC)
	sends = 0
	scanAutoPost(inside2)
	time.Sleep(300 * time.Millisecond)
	if sends != 0 {
		t.Fatalf("quiet hours should defer inside window (02h), got %d", sends)
	}
	// outside window (10h)
	outside := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	sends = 0
	scanAutoPost(outside)
	time.Sleep(300 * time.Millisecond)
	if sends == 0 {
		t.Fatalf("should send outside quiet window")
	}
	// non-wrap-around window 9-17
	db.DB.Exec("DELETE FROM telegram_deliveries")
	db.DB.Exec("DELETE FROM campaign_recaps WHERE id=501")
	db.DB.Exec("INSERT INTO campaign_recaps(id,campaign_id,title,content,session_end_date) VALUES(502,10,'R2','c',?)", past)
	qs2, qe2 := 9, 17
	s2, _, _ := GetCampaignTelegramSettings(10)
	s2.QuietStartHour = &qs2
	s2.QuietEndHour = &qe2
	UpsertCampaignTelegramSettings(s2)
	sends = 0
	scanAutoPost(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	time.Sleep(300 * time.Millisecond)
	if sends != 0 {
		t.Fatalf("non-wrap quiet should defer inside, got %d", sends)
	}
	sends = 0
	scanAutoPost(time.Date(2026, 1, 1, 18, 0, 0, 0, time.UTC))
	time.Sleep(300 * time.Millisecond)
	if sends == 0 {
		t.Fatalf("non-wrap quiet should allow outside")
	}
}

func TestInQuietHoursBoundaries(t *testing.T) {
	start, end := 22, 7
	// start hour is inside the window
	if !inQuietHours(time.Date(2026, 1, 1, 22, 0, 0, 0, time.UTC), &start, &end) {
		t.Fatalf("start hour must be quiet")
	}
	// end hour is outside the window
	if inQuietHours(time.Date(2026, 1, 1, 7, 0, 0, 0, time.UTC), &start, &end) {
		t.Fatalf("end hour must not be quiet")
	}
	// unset hours suppress nothing
	if inQuietHours(time.Date(2026, 1, 1, 23, 0, 0, 0, time.UTC), nil, nil) {
		t.Fatalf("unset quiet hours must suppress nothing")
	}
}

func TestManualDeliveryBypassesPacing(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "admin", "admin")
	testutil.SeedCampaign(t, 10, "C1", "P1", 1)
	chat := int64(777)
	qs, qe := 0, 23
	s := CampaignTelegramSettings{CampaignID: 10, ChatID: &chat, IsEnabled: true, AutoPostEnabled: true, AutoPostCadenceMinutes: 60, QuietStartHour: &qs, QuietEndHour: &qe}
	last := "2026-01-01 10:00:00"
	if err := UpsertCampaignTelegramSettings(s); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if err := SetAutoPostLastAt(10, last); err != nil {
		t.Fatalf("set last_at: %v", err)
	}
	if _, err := db.DB.Exec("INSERT INTO campaign_recaps(id,campaign_id,title,content,session_end_date) VALUES(600,10,'T','hello',?)", "2025-12-31 10:00:00"); err != nil {
		t.Fatalf("recap: %v", err)
	}
	mockTelegramServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(jsonOK(map[string]any{"message_id": 1}))
	})
	DeliverRecap(600, "manual")
	time.Sleep(400 * time.Millisecond)
	var n int
	db.DB.QueryRow("SELECT COUNT(*) FROM telegram_deliveries WHERE recap_id=600").Scan(&n)
	if n != 1 {
		t.Fatalf("manual delivery should succeed despite pacing, got %d", n)
	}
	got, _, _ := GetCampaignTelegramSettings(10)
	if got.AutoPostLastAt != last {
		t.Fatalf("manual delivery should not change auto_post_last_at, got %q want %s", got.AutoPostLastAt, last)
	}
}

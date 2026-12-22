package telegram

import (
	"context"
	"strings"
	"testing"
	"time"

	tgmodels "github.com/go-telegram/bot/models"

	"villum/handlers/testutil"
)

func TestSlidingLimiterWindowAndReset(t *testing.T) {
	now := time.Unix(1000, 0)
	l := newSlidingLimiter(60*time.Second, 2)
	l.now = func() time.Time { return now }

	if !l.allow(1) || !l.allow(1) {
		t.Fatal("first two events should be allowed")
	}
	if l.allow(1) {
		t.Fatal("third event inside the window must be denied")
	}
	if !l.allow(2) {
		t.Fatal("another key must be unaffected")
	}
	now = now.Add(61 * time.Second)
	if !l.allow(1) {
		t.Fatal("allowance should recover after the window elapses")
	}
	l.reset()
	if !l.allow(1) || !l.allow(1) {
		t.Fatal("reset should restore the full allowance")
	}
}

func TestHandleUpdateThrottlesNormalCommands(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "dm", "user")
	if err := UpsertIdentity(1, 111, 111, "dm"); err != nil {
		t.Fatalf("upsert identity: %v", err)
	}
	var sent []string
	recordingMock(t, &sent)

	old := commandLimiter
	now := time.Unix(2000, 0)
	commandLimiter = newSlidingLimiter(60*time.Second, 2)
	commandLimiter.now = func() time.Time { return now }
	t.Cleanup(func() { commandLimiter = old })

	for i := 0; i < 2; i++ {
		sent = nil
		HandleUpdate(context.Background(), messageUpdate(int64(10+i), 111, 111, "/help"))
		if len(sent) == 0 || !strings.Contains(sent[0], "commands") {
			t.Fatalf("command %d should run, got %v", i+1, sent)
		}
	}
	sent = nil
	HandleUpdate(context.Background(), messageUpdate(13, 111, 111, "/characters"))
	if len(sent) != 1 || sent[0] != commandRateMessage {
		t.Fatalf("expected slowdown reply, got %v", sent)
	}
	now = now.Add(61 * time.Second)
	sent = nil
	HandleUpdate(context.Background(), messageUpdate(14, 111, 111, "/characters"))
	if len(sent) == 0 || sent[0] == commandRateMessage {
		t.Fatalf("command should run after the window, got %v", sent)
	}
}

func TestCommandThrottleExemptions(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "dm", "user")
	if err := UpsertIdentity(1, 111, 111, "dm"); err != nil {
		t.Fatalf("upsert identity: %v", err)
	}
	var sent []string
	recordingMock(t, &sent)

	old := commandLimiter
	commandLimiter = newSlidingLimiter(60*time.Second, 1)
	commandLimiter.now = func() time.Time { return time.Unix(3000, 0) }
	t.Cleanup(func() { commandLimiter = old })

	HandleUpdate(context.Background(), messageUpdate(20, 111, 111, "/help"))
	sent = nil
	HandleUpdate(context.Background(), messageUpdate(21, 111, 111, "/characters"))
	if len(sent) != 1 || sent[0] != commandRateMessage {
		t.Fatalf("expected normal command to be throttled, got %v", sent)
	}

	for i, text := range []string{"/login", "/start", "/unlink", "/cancel", "/auth"} {
		sent = nil
		HandleUpdate(context.Background(), messageUpdate(int64(30+i), 111, 111, text))
		if len(sent) == 0 || sent[0] == commandRateMessage {
			t.Fatalf("%s must be exempt from throttling, got %v", text, sent)
		}
	}

	// Callbacks are not commands and stay available while throttled.
	sent = nil
	HandleUpdate(context.Background(), &tgmodels.Update{
		ID: 50,
		CallbackQuery: &tgmodels.CallbackQuery{
			ID:   "cb1",
			From: tgmodels.User{ID: 111, Username: "dm", FirstName: "Dm"},
			Message: tgmodels.MaybeInaccessibleMessage{
				Message: &tgmodels.Message{ID: 10, Chat: tgmodels.Chat{ID: 111}},
			},
			Data: "nav:help",
		},
	})
	joined := strings.Join(sent, "\n")
	if joined == commandRateMessage || !strings.Contains(joined, "commands") {
		t.Fatalf("callback should still run while throttled, got %v", sent)
	}
}

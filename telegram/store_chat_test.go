package telegram

import (
	"testing"

	"villum/db"
	"villum/handlers/testutil"
)

func TestGetIdentityChatByUserID(t *testing.T) {
	setupTelegramDB(t)
	defer testutil.CloseDB(t)
	testutil.SeedUser(t, 1, "dm", "user")
	if err := UpsertIdentity(1, 777, 888, "dm"); err != nil {
		t.Fatalf("upsert identity: %v", err)
	}
	chatID, ok := GetIdentityChatByUserID(1)
	if !ok || chatID != 888 {
		t.Fatalf("expected bound chat 888, got ok=%v chat=%d", ok, chatID)
	}
	if _, ok := GetIdentityChatByUserID(2); ok {
		t.Fatalf("missing user must not resolve a chat id")
	}
	if _, err := db.DB.Exec("UPDATE telegram_identities SET telegram_chat_id=0 WHERE user_id=1"); err != nil {
		t.Fatalf("zero chat: %v", err)
	}
	if _, ok := GetIdentityChatByUserID(1); ok {
		t.Fatalf("zero chat id must be rejected")
	}
	if _, err := db.DB.Exec("UPDATE telegram_identities SET telegram_chat_id=NULL WHERE user_id=1"); err != nil {
		t.Fatalf("null chat: %v", err)
	}
	if _, ok := GetIdentityChatByUserID(1); ok {
		t.Fatalf("null chat id must be rejected")
	}
}

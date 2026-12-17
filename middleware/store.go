package middleware

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"log"
	"sync"
	"time"

	"villum/models"
)

// SessionStore defines the interface for session storage backends.
type SessionStore interface {
	Create(userID int64, username, role, ip string) string
	// CreateWithAuth is Create plus the login method ("password"/"oidc")
	// and the OIDC subject for SSO sessions ("" for password logins).
	CreateWithAuth(userID int64, username, role, ip, authMethod, oidcSub string) string
	Get(sessionID string) *models.AuthSession
	Delete(sessionID string)
	// DeleteUserSessions removes every session belonging to a user and clears
	// the in-memory cache entries, so account closure takes effect immediately
	// instead of waiting for the 24h expiry.
	DeleteUserSessions(userID int64)
	Cleanup()
}

// MemoryStore is an in-memory session store backed by a map + RWMutex.
// It remains available as a fallback and for testing.
type MemoryStore struct {
	mu       sync.RWMutex
	sessions map[string]*models.AuthSession
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{sessions: make(map[string]*models.AuthSession)}
}

func (s *MemoryStore) Create(userID int64, username, role, ip string) string {
	return s.CreateWithAuth(userID, username, role, ip, "password", "")
}

func (s *MemoryStore) CreateWithAuth(userID int64, username, role, ip, authMethod, oidcSub string) string {
	id := generateSessionID()
	now := time.Now()
	s.mu.Lock()
	s.sessions[id] = &models.AuthSession{
		ID:         id,
		UserID:     userID,
		Username:   username,
		Role:       role,
		IP:         ip,
		CreatedAt:  now,
		ExpiresAt:  now.Add(SessionTTL()),
		AuthMethod: authMethod,
		OIDCSub:    oidcSub,
	}
	s.mu.Unlock()
	return id
}

func (s *MemoryStore) Get(sessionID string) *models.AuthSession {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[sessionID]
	if !ok {
		return nil
	}
	now := time.Now()
	if now.After(sess.ExpiresAt) {
		return nil
	}
	ttl := SessionTTL()
	if sess.ExpiresAt.Sub(now) < ttl/2 {
		sess.ExpiresAt = now.Add(ttl)
	}
	return sess
}

func (s *MemoryStore) Delete(sessionID string) {
	s.mu.Lock()
	delete(s.sessions, sessionID)
	s.mu.Unlock()
}

func (s *MemoryStore) DeleteUserSessions(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, sess := range s.sessions {
		if sess.UserID == userID {
			delete(s.sessions, id)
		}
	}
}

func (s *MemoryStore) Cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for id, sess := range s.sessions {
		if now.After(sess.ExpiresAt) {
			delete(s.sessions, id)
		}
	}
}

// DBSessionStore is a SQLite-backed session store with an in-memory read cache.
type DBSessionStore struct {
	db    *sql.DB
	cache sync.Map // map[string]*models.AuthSession
	mu    sync.Mutex
}

func NewDBSessionStore(db *sql.DB) *DBSessionStore {
	return &DBSessionStore{db: db}
}

func (s *DBSessionStore) Create(userID int64, username, role, ip string) string {
	return s.CreateWithAuth(userID, username, role, ip, "password", "")
}

func (s *DBSessionStore) CreateWithAuth(userID int64, username, role, ip, authMethod, oidcSub string) string {
	id := generateSessionID()
	now := time.Now()
	expiresAt := now.Add(SessionTTL())

	sess := &models.AuthSession{
		ID:         id,
		UserID:     userID,
		Username:   username,
		Role:       role,
		IP:         ip,
		CreatedAt:  now,
		ExpiresAt:  expiresAt,
		AuthMethod: authMethod,
		OIDCSub:    oidcSub,
	}

	_, err := s.db.Exec(
		`INSERT INTO auth_sessions (id, user_id, username, role, ip, created_at, expires_at, auth_method, oidc_sub) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, userID, username, role, ip, now.UTC().Format(time.RFC3339), expiresAt.UTC().Format(time.RFC3339), authMethod, oidcSub,
	)
	if err != nil {
		log.Printf("DBSessionStore.Create: %v", err)
		// Fall back to returning the ID even if DB write fails
	}

	s.cache.Store(id, sess)
	return id
}

// maybeExtendSession slides the expiry forward when less than half of the
// configured TTL remains. The caller must hold s.mu. A DB failure is logged and
// leaves the old expiry in place so the next lookup retries.
func (s *DBSessionStore) maybeExtendSession(sess *models.AuthSession, now time.Time) {
	ttl := SessionTTL()
	if sess.ExpiresAt.Sub(now) >= ttl/2 {
		return
	}
	newExpiry := now.Add(ttl)
	if _, err := s.db.Exec(
		`UPDATE auth_sessions SET expires_at = ? WHERE id = ?`,
		newExpiry.UTC().Format(time.RFC3339), sess.ID,
	); err != nil {
		log.Printf("DBSessionStore.Get: extend session %s: %v", sess.ID, err)
		return
	}
	sess.ExpiresAt = newExpiry
}

func (s *DBSessionStore) Get(sessionID string) *models.AuthSession {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check cache first
	if cached, ok := s.cache.Load(sessionID); ok {
		sess := cached.(*models.AuthSession)
		now := time.Now().UTC()
		if now.After(sess.ExpiresAt) {
			s.cache.Delete(sessionID)
			return nil
		}
		s.maybeExtendSession(sess, now)
		return sess
	}

	// Cache miss — read from DB
	var createdAt, expiresAt string
	sess := &models.AuthSession{ID: sessionID}
	err := s.db.QueryRow(
		`SELECT user_id, username, role, ip, created_at, expires_at, auth_method, oidc_sub FROM auth_sessions WHERE id = ?`,
		sessionID,
	).Scan(&sess.UserID, &sess.Username, &sess.Role, &sess.IP, &createdAt, &expiresAt, &sess.AuthMethod, &sess.OIDCSub)

	if err != nil {
		return nil // not found or DB error
	}

	var parseErr error
	sess.CreatedAt, parseErr = time.Parse(time.RFC3339, createdAt)
	if parseErr != nil {
		log.Printf("DBSessionStore.Get: corrupt created_at for session %s: %v", sessionID, parseErr)
		s.Delete(sessionID)
		return nil
	}
	sess.ExpiresAt, parseErr = time.Parse(time.RFC3339, expiresAt)
	if parseErr != nil {
		log.Printf("DBSessionStore.Get: corrupt expires_at for session %s: %v", sessionID, parseErr)
		s.Delete(sessionID)
		return nil
	}

	now := time.Now().UTC()
	if now.After(sess.ExpiresAt) {
		s.Delete(sessionID)
		return nil
	}

	s.maybeExtendSession(sess, now)
	s.cache.Store(sessionID, sess)
	return sess
}

func (s *DBSessionStore) Delete(sessionID string) {
	s.cache.Delete(sessionID)
	_, err := s.db.Exec(`DELETE FROM auth_sessions WHERE id = ?`, sessionID)
	if err != nil {
		log.Printf("DBSessionStore.Delete: %v", err)
	}
}

func (s *DBSessionStore) DeleteUserSessions(userID int64) {
	s.cache.Range(func(key, value any) bool {
		if sess, ok := value.(*models.AuthSession); ok && sess.UserID == userID {
			s.cache.Delete(key)
		}
		return true
	})
	_, err := s.db.Exec(`DELETE FROM auth_sessions WHERE user_id = ?`, userID)
	if err != nil {
		log.Printf("DBSessionStore.DeleteUserSessions: %v", err)
	}
}

func (s *DBSessionStore) Cleanup() {
	// Remove expired from DB
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`DELETE FROM auth_sessions WHERE expires_at < ?`, now)
	if err != nil {
		log.Printf("DBSessionStore.Cleanup: %v", err)
	}

	// Remove expired from cache
	s.cache.Range(func(key, value any) bool {
		sess := value.(*models.AuthSession)
		if time.Now().After(sess.ExpiresAt) {
			s.cache.Delete(key)
		}
		return true
	})
}

func generateSessionID() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

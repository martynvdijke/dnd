package migrations

// migration072SQL adds short-lived one-time handoff codes for the mobile
// custom-tab OIDC flow. Only the SHA-256 hex of each code is stored; a code is
// consumed atomically by setting used_at and expires after two minutes.
var migration072SQL = `
CREATE TABLE IF NOT EXISTS mobile_auth_codes (
    code_hash TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL,
    expires_at TEXT NOT NULL,
    used_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_mobile_auth_codes_expires_at ON mobile_auth_codes(expires_at);
`

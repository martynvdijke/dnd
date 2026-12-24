package migrations

// migration073SQL adds device pairing authorizations for the 6-character
// companion login. The high-entropy device code and the short user code are
// stored only as SHA-256 hex digests; the row is bound to a user when the
// signed-in browser approves the code and consumed once by the polling app.
var migration073SQL = `
CREATE TABLE IF NOT EXISTS device_authorizations (
    device_code_hash TEXT PRIMARY KEY,
    user_code_hash TEXT NOT NULL UNIQUE,
    device_name TEXT NOT NULL DEFAULT '',
    ip TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL,
    expires_at INTEGER NOT NULL,
    user_id INTEGER NULL REFERENCES users(id) ON DELETE SET NULL,
    approved_at INTEGER NULL,
    denied_at INTEGER NULL,
    consumed_at INTEGER NULL
);
CREATE INDEX IF NOT EXISTS idx_device_authorizations_expires_at ON device_authorizations(expires_at);
`

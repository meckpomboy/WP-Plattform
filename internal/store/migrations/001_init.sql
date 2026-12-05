CREATE TABLE users (
    id             INTEGER PRIMARY KEY,
    username       TEXT    NOT NULL UNIQUE,
    pw_hash        BLOB    NOT NULL,
    totp_secret_enc BLOB   NOT NULL,
    totp_last_step INTEGER NOT NULL DEFAULT 0,
    created_at     INTEGER NOT NULL
);

CREATE TABLE sessions (
    id_hash    TEXT    PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    csrf       TEXT    NOT NULL,
    mfa_done   INTEGER NOT NULL,
    created_at INTEGER NOT NULL,
    last_seen  INTEGER NOT NULL,
    ip         TEXT    NOT NULL
);

CREATE TABLE login_attempts (
    id INTEGER PRIMARY KEY,
    ip TEXT    NOT NULL,
    ts INTEGER NOT NULL
);
CREATE INDEX login_attempts_ip ON login_attempts(ip, ts);

CREATE TABLE audit_log (
    id      INTEGER PRIMARY KEY,
    user_id INTEGER,
    action  TEXT    NOT NULL,
    target  TEXT    NOT NULL,
    ip      TEXT    NOT NULL,
    ts      INTEGER NOT NULL
);

CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value BLOB NOT NULL
);

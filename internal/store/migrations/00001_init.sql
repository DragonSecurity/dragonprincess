-- +goose Up

-- The site owner. Exactly one row, created on first boot. The handle is the
-- opaque WebAuthn user handle (random, never displayed).
CREATE TABLE owner (
    id           INTEGER PRIMARY KEY CHECK (id = 1),
    handle       BLOB    NOT NULL,
    display_name TEXT    NOT NULL,
    created_at   TEXT    NOT NULL
);

CREATE TABLE profile (
    id              INTEGER PRIMARY KEY CHECK (id = 1),
    name            TEXT NOT NULL DEFAULT '',
    headline        TEXT NOT NULL DEFAULT '',
    location        TEXT NOT NULL DEFAULT '',
    availability    TEXT NOT NULL DEFAULT '',
    bio_md          TEXT NOT NULL DEFAULT '',
    avatar_media_id TEXT REFERENCES media (id) ON DELETE SET NULL,
    links           TEXT NOT NULL DEFAULT '[]', -- JSON [{label,url}]
    skills          TEXT NOT NULL DEFAULT '[]', -- JSON [{name,items[]}]
    updated_at      TEXT NOT NULL
);

CREATE TABLE projects (
    id             TEXT PRIMARY KEY,
    slug           TEXT    NOT NULL UNIQUE,
    title          TEXT    NOT NULL,
    summary        TEXT    NOT NULL DEFAULT '',
    body_md        TEXT    NOT NULL DEFAULT '',
    build_md       TEXT    NOT NULL DEFAULT '', -- "how I built it"
    stack          TEXT    NOT NULL DEFAULT '[]',
    repo_url       TEXT    NOT NULL DEFAULT '',
    live_url       TEXT    NOT NULL DEFAULT '',
    cover_media_id TEXT REFERENCES media (id) ON DELETE SET NULL,
    featured       INTEGER NOT NULL DEFAULT 0,
    sort_order     INTEGER NOT NULL DEFAULT 0,
    status         TEXT    NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    published_at   TEXT,
    created_at     TEXT    NOT NULL,
    updated_at     TEXT    NOT NULL
);
CREATE INDEX projects_public ON projects (status, published_at);

CREATE TABLE posts (
    id             TEXT PRIMARY KEY,
    slug           TEXT NOT NULL UNIQUE,
    title          TEXT NOT NULL,
    summary        TEXT NOT NULL DEFAULT '',
    body_md        TEXT NOT NULL DEFAULT '',
    tags           TEXT NOT NULL DEFAULT '[]',
    cover_media_id TEXT REFERENCES media (id) ON DELETE SET NULL,
    status         TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    published_at   TEXT,
    created_at     TEXT NOT NULL,
    updated_at     TEXT NOT NULL
);
CREATE INDEX posts_public ON posts (status, published_at);

CREATE TABLE experience (
    id           TEXT PRIMARY KEY,
    organization TEXT    NOT NULL,
    role         TEXT    NOT NULL,
    location     TEXT    NOT NULL DEFAULT '',
    url          TEXT    NOT NULL DEFAULT '',
    start_date   TEXT    NOT NULL, -- YYYY-MM
    end_date     TEXT,             -- YYYY-MM, NULL = present
    summary_md   TEXT    NOT NULL DEFAULT '',
    highlights   TEXT    NOT NULL DEFAULT '[]',
    stack        TEXT    NOT NULL DEFAULT '[]',
    sort_order   INTEGER NOT NULL DEFAULT 0,
    created_at   TEXT    NOT NULL,
    updated_at   TEXT    NOT NULL
);

-- Uploaded images live in the database so the single SQLite file (and its
-- Litestream replica) is the entire site. id is the sha256 of the bytes.
CREATE TABLE media (
    id           TEXT PRIMARY KEY,
    content_type TEXT    NOT NULL,
    size         INTEGER NOT NULL,
    alt          TEXT    NOT NULL DEFAULT '',
    data         BLOB    NOT NULL,
    created_at   TEXT    NOT NULL
);

CREATE TABLE credentials (
    id           TEXT PRIMARY KEY, -- base64url credential id
    name         TEXT NOT NULL,
    data         TEXT NOT NULL,    -- JSON webauthn.Credential
    created_at   TEXT NOT NULL,
    last_used_at TEXT
);

-- Bearer secrets are stored only as sha256 hashes.
CREATE TABLE sessions (
    token_hash TEXT PRIMARY KEY,
    created_at TEXT NOT NULL,
    expires_at TEXT NOT NULL,
    user_agent TEXT NOT NULL DEFAULT ''
);

CREATE TABLE enroll_tokens (
    token_hash TEXT PRIMARY KEY,
    expires_at TEXT NOT NULL,
    used_at    TEXT
);

CREATE TABLE ceremonies (
    id         TEXT PRIMARY KEY,
    kind       TEXT NOT NULL CHECK (kind IN ('register', 'login')),
    data       TEXT NOT NULL, -- JSON webauthn.SessionData
    enroll     TEXT,          -- enroll token hash, for register ceremonies
    expires_at TEXT NOT NULL
);

-- +goose Down
DROP TABLE ceremonies;
DROP TABLE enroll_tokens;
DROP TABLE sessions;
DROP TABLE credentials;
DROP TABLE experience;
DROP TABLE posts;
DROP TABLE projects;
DROP TABLE profile;
DROP TABLE media;
DROP TABLE owner;

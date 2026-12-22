-- +goose Up
CREATE TABLE users (
    id              BIGINT PRIMARY KEY,
    username        VARCHAR(32) UNIQUE NOT NULL,
    display_name    VARCHAR(64) NOT NULL,
    email           VARCHAR(255) UNIQUE NOT NULL,
    avatar_url      TEXT,
    password_hash   TEXT,
    byok_provider   VARCHAR(20),
    byok_api_key_enc BYTEA,
    system_role     VARCHAR(16) NOT NULL DEFAULT 'user',
    is_banned       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE hubs (
    id              BIGINT PRIMARY KEY,
    name            VARCHAR(100) NOT NULL,
    slug            VARCHAR(100) UNIQUE NOT NULL,
    primary_mode    VARCHAR(16) NOT NULL DEFAULT 'work',
    owner_id        BIGINT NOT NULL REFERENCES users(id),
    icon_url        TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE hub_members (
    hub_id          BIGINT NOT NULL REFERENCES hubs(id) ON DELETE CASCADE,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role            VARCHAR(16) NOT NULL DEFAULT 'member',
    joined_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (hub_id, user_id)
);

CREATE TABLE rooms (
    id              BIGINT PRIMARY KEY,
    hub_id          BIGINT NOT NULL REFERENCES hubs(id) ON DELETE CASCADE,
    name            VARCHAR(80) NOT NULL,
    mode_type       VARCHAR(16) NOT NULL DEFAULT 'chat',
    topic           TEXT,
    is_private      BOOLEAN NOT NULL DEFAULT FALSE,
    position        INT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE messages (
    id              BIGINT NOT NULL,
    room_id         BIGINT NOT NULL,
    thread_root_id  BIGINT,
    sender_id       BIGINT,
    sender_type     VARCHAR(12) NOT NULL DEFAULT 'user',
    content         TEXT NOT NULL,
    attachments     JSONB NOT NULL DEFAULT '[]'::jsonb,
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    edited_at       TIMESTAMPTZ,
    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

CREATE INDEX idx_messages_room_id_desc ON messages (room_id, id DESC);
CREATE INDEX idx_messages_thread ON messages (thread_root_id, id ASC)
    WHERE thread_root_id IS NOT NULL;

CREATE TABLE messages_2026_12 PARTITION OF messages
    FOR VALUES FROM ('2026-12-01T00:00:00Z') TO ('2027-01-01T00:00:00Z');
CREATE TABLE messages_2027_01 PARTITION OF messages
    FOR VALUES FROM ('2027-01-01T00:00:00Z') TO ('2027-02-01T00:00:00Z');

CREATE TABLE system_settings (
    key             VARCHAR(64) PRIMARY KEY,
    value           JSONB NOT NULL,
    description     TEXT,
    updated_by      BIGINT REFERENCES users(id),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS system_settings;
DROP TABLE IF EXISTS messages_2027_01;
DROP TABLE IF EXISTS messages_2026_12;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS rooms;
DROP TABLE IF EXISTS hub_members;
DROP TABLE IF EXISTS hubs;
DROP TABLE IF EXISTS users;

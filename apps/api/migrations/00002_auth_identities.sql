-- +goose Up
CREATE TABLE auth_identities (
    provider          VARCHAR(32) NOT NULL,
    provider_user_id  TEXT NOT NULL,
    user_id           BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    email             VARCHAR(255),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (provider, provider_user_id)
);

CREATE INDEX idx_auth_identities_user_id ON auth_identities (user_id);

-- +goose Down
DROP TABLE IF EXISTS auth_identities;

-- Dev-only seed data. Never run this in production.
-- Fixed Snowflake-style IDs keep repeat runs idempotent.

INSERT INTO users (
    id, username, display_name, email, avatar_url, password_hash,
    byok_provider, byok_api_key_enc, system_role, is_banned
) VALUES (
    1900000000000000001, 'dev_user', 'Local Dev', 'dev@cofun.local',
    NULL, NULL, NULL, NULL, 'user', FALSE
) ON CONFLICT (id) DO NOTHING;

INSERT INTO hubs (id, name, slug, primary_mode, owner_id, icon_url)
VALUES (
    1900000000000000101, 'Local Dev Hub', 'local-dev-hub', 'study',
    1900000000000000001, NULL
) ON CONFLICT (id) DO NOTHING;

INSERT INTO hub_members (hub_id, user_id, role)
VALUES (1900000000000000101, 1900000000000000001, 'owner')
ON CONFLICT (hub_id, user_id) DO NOTHING;

INSERT INTO rooms (id, hub_id, name, mode_type, topic, is_private, position)
VALUES (
    1900000000000000102, 1900000000000000101, 'study-room', 'study',
    'Local development room', FALSE, 0
) ON CONFLICT (id) DO NOTHING;

INSERT INTO system_settings (key, value, description, updated_by)
VALUES
    ('ai.free_daily_limit', '{"limit": 15}'::jsonb, 'Free account AI calls per day', 1900000000000000001),
    ('ai.kill_switch', '{"enabled": false}'::jsonb, 'System-wide AI kill switch', 1900000000000000001),
    ('feature.study_mode', '{"enabled": true}'::jsonb, 'Study mode feature flag', 1900000000000000001)
ON CONFLICT (key) DO NOTHING;

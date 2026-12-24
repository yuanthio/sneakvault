DROP INDEX IF EXISTS idx_password_reset_tokens_user_active;
DROP TABLE IF EXISTS password_reset_tokens;

ALTER TABLE users
    DROP COLUMN IF EXISTS token_version;

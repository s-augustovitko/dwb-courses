-- +goose Up
ALTER TABLE orders ADD COLUMN token_version INTEGER NOT NULL DEFAULT 0 CHECK (token_version >= 0); -- version of the derived public bearer token

-- +goose Down
ALTER TABLE orders DROP COLUMN token_version;

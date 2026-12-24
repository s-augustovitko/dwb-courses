-- +goose Up
-- Lowercase, accent-free names, document and email for the staff search; the Go migration 0013 fills existing rows.
ALTER TABLE submissions ADD COLUMN search_text TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE submissions DROP COLUMN search_text;

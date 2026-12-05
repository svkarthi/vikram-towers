-- +goose Up
-- Enable UUID generation and GiST btree index support (required for reservation date-range exclusion constraints).
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- +goose Down
-- Extensions are intentionally left installed on downgrade to avoid breaking dependent objects.
SELECT 1;

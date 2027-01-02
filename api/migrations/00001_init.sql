-- The first migration creates no table: each story adds the tables it needs.
-- It proves that the migration path works, locally, in tests and in production.

-- +goose Up
SELECT 1;

-- +goose Down
SELECT 1;

-- +goose Up
-- Merging two guests drops the duplicate row after its stays move to the kept guest.
grant delete on guest to app;

-- +goose Down
revoke delete on guest from app;

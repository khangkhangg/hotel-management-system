-- +goose Up
-- Which site a line is about and a short why, so the log can show them and retry.
alter table sync_log add column channel text not null default '';
alter table sync_log add column reason text not null default '';

-- +goose Down
alter table sync_log drop column reason;
alter table sync_log drop column channel;

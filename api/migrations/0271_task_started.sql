-- +goose Up
-- When a cleaner pressed Start, so the phone can say "Started 11:19, usually 38 min".
alter table housekeeping_task add column started_at timestamptz;

-- +goose Down
alter table housekeeping_task drop column started_at;

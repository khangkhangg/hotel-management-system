-- +goose Up
-- A declined leave request says why, so the person who asked is not left guessing.
alter table schedule_leave add column decline_reason text not null default '';

-- +goose Down
alter table schedule_leave drop column decline_reason;

-- +goose Up
-- A snoozed item hides until snoozed_until. A closed item hides until something newer arrives.
alter table work_item_state add column snoozed_until timestamptz, add column closed_at timestamptz;

-- +goose Down
alter table work_item_state drop column closed_at, drop column snoozed_until;

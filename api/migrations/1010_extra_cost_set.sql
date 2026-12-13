-- +goose Up
-- A hotel may pay nothing for an extra, which is not the same as never having said what it pays.
alter table extra add column cost_set boolean not null default false;

-- +goose Down
alter table extra drop column cost_set;

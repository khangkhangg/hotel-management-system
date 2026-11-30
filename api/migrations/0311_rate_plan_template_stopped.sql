-- +goose Up
-- A chain stops a plan: no property can link it again. Plans already linked keep running.
alter table rate_plan_template add column stopped_at timestamptz;

-- +goose Down
alter table rate_plan_template drop column stopped_at;

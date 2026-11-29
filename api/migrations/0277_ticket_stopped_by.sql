-- +goose Up
-- Who stopped selling the night from the problem row (the front desk or a manager).
alter table maintenance_ticket add column blocked_by uuid references app_user (id);

-- +goose Down
alter table maintenance_ticket drop column blocked_by;

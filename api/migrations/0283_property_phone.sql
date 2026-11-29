-- +goose Up
-- The number a guest calls on a night arrival (shown on the reconfirm page when set).
alter table property add column phone text;

-- +goose Down
alter table property drop column phone;

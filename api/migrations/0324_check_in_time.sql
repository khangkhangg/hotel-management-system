-- +goose Up
-- The time a guest can come to the room, shown on the confirmation. Empty until the owner sets it.
alter table property add column check_in_time text not null default ''
    check (check_in_time = '' or check_in_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$');

-- +goose Down
alter table property drop column check_in_time;

-- +goose Up
-- Who took the item in. A valuable also needs a safe place, checked by the API.
alter table lost_item add column received_by uuid references app_user (id);

-- +goose Down
alter table lost_item drop column received_by;

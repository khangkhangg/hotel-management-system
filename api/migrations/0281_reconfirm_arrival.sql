-- +goose Up
alter table reconfirm add column arrival text; -- the time the guest said they expect to arrive, HH:MM in the hotel's time

-- +goose Down
alter table reconfirm drop column arrival;

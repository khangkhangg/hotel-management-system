-- +goose Up
alter table booking_risk add column asked_at timestamptz; -- when staff asked the guest to confirm; the booking stays in the queue

-- +goose Down
alter table booking_risk drop column asked_at;

-- +goose Up
-- The share of a booking a guest sends by bank transfer to hold it. 0 means the whole bill.
alter table payment_type add column deposit_percent integer not null default 0 check (deposit_percent between 0 and 100);

-- +goose Down
alter table payment_type drop column deposit_percent;

-- +goose Up
-- A rate plan may have a lowest price for one night, in minor units. Nothing sets a night under it. Empty means no lowest price.
alter table rate_plan add column lowest_price bigint check (lowest_price > 0);

-- +goose Down
alter table rate_plan drop column lowest_price;

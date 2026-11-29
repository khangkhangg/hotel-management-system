-- +goose Up
-- The card provider said the payment failed or the checkout expired. Cleared by nothing: a paid booking stops being pending.
alter table reservation add column card_failed_at timestamptz;

-- +goose Down
alter table reservation drop column card_failed_at;

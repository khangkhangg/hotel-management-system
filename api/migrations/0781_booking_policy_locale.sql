-- +goose Up
-- The policy words the guest ticked, and the language of this booking. A returning guest can book in another language, so the language belongs to the booking.
alter table reservation add column policy_version text not null default '', add column locale text not null default '';

-- +goose Down
alter table reservation drop column policy_version, drop column locale;

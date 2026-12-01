-- +goose Up
-- What a guest agreed to when sending allergy answers. It sits on the diet row, so forgetting the guest erases it.
alter table reservation_diet add column consent_at timestamptz, add column consent_text text, add column consent_lang text;

-- +goose Down
alter table reservation_diet drop column consent_at, drop column consent_text, drop column consent_lang;

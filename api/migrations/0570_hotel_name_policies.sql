-- +goose Up
-- The name the guest site and the staff header show. Empty means the property name.
alter table property add column display_name text not null default '' check (char_length(display_name) <= 100);

-- Structured policies are texts per language, like the free text, which stays as "other" (field policies).
alter table property_text drop constraint property_text_field_check;
alter table property_text add constraint property_text_field_check check (field in
  ('tagline', 'description', 'policies', 'checkIn', 'checkOut', 'children', 'pets', 'smoking', 'houseRules', 'paymentDeposit'));

-- Whether a guest must tick "I have read the hotel policies" before booking.
alter table property_brand add column require_policy_ack boolean not null default true;

-- +goose Down
alter table property_brand drop column require_policy_ack;
alter table property_text drop constraint property_text_field_check;
delete from property_text where field not in ('tagline', 'description', 'policies');
alter table property_text add constraint property_text_field_check check (field in ('tagline', 'description', 'policies'));
alter table property drop column display_name;

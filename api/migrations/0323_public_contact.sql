-- +goose Up
-- How a guest reaches the hotel, shown in the footer of every guest page. Empty until the owner fills it in.
alter table property
  add column contact_phone text not null default '',
  add column contact_email text not null default '';

-- +goose Down
alter table property drop column contact_email, drop column contact_phone;

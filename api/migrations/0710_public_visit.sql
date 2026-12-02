-- +goose Up
-- How a guest finds the hotel: a map point and a WhatsApp number, shown on the guest page. Empty until the owner fills them in.
alter table property
  add column map_url text not null default '',
  add column whatsapp text not null default '';

-- +goose Down
alter table property drop column whatsapp, drop column map_url;

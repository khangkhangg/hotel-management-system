-- +goose Up
-- The WhatsApp number, the map link or point, and the check-out time the guest pages show. Empty means not shown.
alter table property
  add column contact_whatsapp text not null default '',
  add column map_link text not null default '',
  add column check_out_time text not null default ''
    check (check_out_time = '' or check_out_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$');

-- +goose Down
alter table property drop column check_out_time, drop column map_link, drop column contact_whatsapp;

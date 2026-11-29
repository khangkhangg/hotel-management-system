-- +goose Up
-- Found in is the room or place the item turned up. Kept in (location) is the shelf or safe.
alter table lost_item add column found_in text not null default '' check (char_length(found_in) <= 200);

alter table lost_item add unique (id, organization_id);

-- One small photo per item, kept with it. The type is sniffed by the server, never taken from the client.
create table lost_item_photo (
  item_id uuid primary key,
  organization_id uuid not null references organization (id),
  content_type text not null check (content_type in ('image/png', 'image/jpeg', 'image/webp')),
  data bytea not null check (octet_length(data) <= 2097152),
  created_at timestamptz not null,
  foreign key (item_id, organization_id) references lost_item (id, organization_id)
);

-- +goose StatementBegin
do $$ begin
  alter table lost_item_photo enable row level security;
  alter table lost_item_photo force row level security;
  create policy lost_item_photo_isolation on lost_item_photo using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
    with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
  grant select, insert, update on lost_item_photo to app;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table lost_item_photo;
alter table lost_item drop constraint lost_item_id_organization_id_key;
alter table lost_item drop column found_in;

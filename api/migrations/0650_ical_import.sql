-- +goose Up
-- Calendar links of booking sites (Airbnb, Booking.com, any iCal address). Each one closes one unit of a room type on the nights it lists.
create table ical_import (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  room_type_id uuid not null,
  name text not null check (btrim(name) <> ''),
  url text not null check (url like 'https://%'),
  created_at timestamptz not null,
  last_sync_at timestamptz,
  last_error text not null default '',
  nights integer not null default 0,
  conflicts integer not null default 0,
  unique (id, organization_id),
  foreign key (room_type_id, organization_id) references room_type (id, organization_id) on delete cascade,
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- The nights one link has closed. Only dates are kept, never guest names or notes.
-- applied is false when the night was already sold here, so nothing was closed and nothing must be released.
create table ical_import_block (
  import_id uuid not null,
  organization_id uuid not null,
  room_type_id uuid not null,
  date date not null,
  applied boolean not null,
  primary key (import_id, date),
  foreign key (import_id, organization_id) references ical_import (id, organization_id) on delete cascade
);
create index ical_import_block_night on ical_import_block (room_type_id, date);

alter table ical_import enable row level security;
create policy ical_import_isolation on ical_import using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update, delete on ical_import to app;

alter table ical_import_block enable row level security;
create policy ical_import_block_isolation on ical_import_block using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update, delete on ical_import_block to app;

-- The sweeper has no organization, so it lists the links through this function, which runs as the table owner.
-- +goose StatementBegin
create function ical_imports_all() returns table (id uuid, organization_id uuid, property_id uuid, room_type_id uuid, url text)
  language sql stable security definer set search_path = public, pg_temp as $$
  select i.id, i.organization_id, i.property_id, i.room_type_id, i.url from ical_import i
$$;
-- +goose StatementEnd
revoke all on function ical_imports_all() from public;
grant execute on function ical_imports_all() to app;

-- +goose Down
drop function ical_imports_all();
drop table ical_import_block;
drop table ical_import;

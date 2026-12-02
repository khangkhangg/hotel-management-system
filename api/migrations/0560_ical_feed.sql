-- +goose Up
-- One secret calendar link per room type. Booking sites read it to close the nights that are sold out.
create table ical_feed (
  room_type_id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  token text not null unique check (length(token) >= 32),
  created_at timestamptz not null,
  foreign key (room_type_id, organization_id) references room_type (id, organization_id) on delete cascade,
  foreign key (property_id, organization_id) references property (id, organization_id)
);
alter table ical_feed enable row level security;
create policy ical_feed_isolation on ical_feed using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update, delete on ical_feed to app;

-- The link is opened with no sign-in, so this function finds the owner of a token. It runs as the table owner, which row level security skips.
-- +goose StatementBegin
create function ical_feed_lookup(p_token text) returns table (organization_id uuid, property_id uuid, room_type_id uuid)
language sql stable security definer set search_path = public, pg_temp as $$
  select f.organization_id, f.property_id, f.room_type_id from ical_feed f where f.token = p_token
$$;
-- +goose StatementEnd
revoke all on function ical_feed_lookup(text) from public;
grant execute on function ical_feed_lookup(text) to app;

-- +goose Down
drop function ical_feed_lookup(text);
drop table ical_feed;

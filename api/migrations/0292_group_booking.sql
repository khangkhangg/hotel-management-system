-- +goose Up
-- A group booking: one party with a block of rooms and a date when the unused rooms go back.
-- The block is a count, not a hold on inventory. The stays are normal bookings linked by their code.
create table group_booking (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  name text not null check (btrim(name) <> '' and char_length(name) <= 200),
  contact_name text not null default '' check (char_length(contact_name) <= 200),
  contact_email text not null default '' check (char_length(contact_email) <= 200),
  arrival date not null,
  departure date not null check (departure > arrival),
  rooms int not null check (rooms between 1 and 500),
  release_on date,
  status text not null default 'open' check (status in ('open', 'released')),
  released_at timestamptz,
  created_by uuid references app_user (id),
  created_at timestamptz not null,
  foreign key (property_id, organization_id) references property (id, organization_id),
  unique (id, organization_id)
);
create index group_booking_property_idx on group_booking (property_id, arrival);

create table group_booking_stay (
  group_id uuid not null,
  organization_id uuid not null references organization (id),
  reservation_id uuid not null unique,
  linked_at timestamptz not null,
  primary key (group_id, reservation_id),
  foreign key (group_id, organization_id) references group_booking (id, organization_id),
  foreign key (reservation_id, organization_id) references reservation (id, organization_id)
);

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['group_booking', 'group_booking_stay'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
      with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
  end loop;
end $$;
-- +goose StatementEnd
grant select, insert, update on group_booking to app;
grant select, insert on group_booking_stay to app;

-- +goose Down
drop table group_booking_stay;
drop table group_booking;

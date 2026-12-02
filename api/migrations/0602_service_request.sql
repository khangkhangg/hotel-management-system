-- +goose Up
-- A guest's ask for a service (extra by request). The slot is the hotel's own wall clock, so it needs no time zone arithmetic to show or compare.
create table service_request (
  id uuid primary key,
  organization_id uuid not null references organization(id),
  property_id uuid not null,
  reservation_id uuid not null,
  extra_id uuid not null references extra (id),
  slot_date date,
  slot_time time,
  people integer not null check (people between 1 and 50),
  note text not null default '' check (char_length(note) <= 1000),
  status text not null default 'pending' check (status in ('pending', 'confirmed', 'declined', 'done')),
  reason text not null default '' check (char_length(reason) <= 500),
  created_at timestamptz not null,
  decided_at timestamptz,
  check ((slot_date is null) = (slot_time is null)),
  foreign key (property_id, organization_id) references property (id, organization_id),
  foreign key (reservation_id, organization_id) references reservation (id, organization_id)
);
create index service_request_property_idx on service_request (property_id, status, created_at desc);
create index service_request_extra_day_idx on service_request (extra_id, slot_date);
alter table service_request enable row level security;
alter table service_request force row level security;
create policy service_request_isolation on service_request
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update on service_request to app;

-- +goose Down
drop table service_request;

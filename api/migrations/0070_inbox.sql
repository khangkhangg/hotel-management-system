-- +goose Up
-- The Inbox: a maintenance ticket can name the stay it came from, and a guest can ask for new dates.
alter table maintenance_ticket add column reservation_id uuid;
alter table maintenance_ticket add foreign key (reservation_id, organization_id) references reservation (id, organization_id);

create table date_change_request (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  reservation_id uuid not null,
  new_from date not null,
  new_to date not null,
  note text not null default '' check (char_length(note) <= 1000),
  status text not null default 'pending' check (status in ('pending', 'approved', 'declined')),
  created_at timestamptz not null,
  decided_at timestamptz,
  check (new_to > new_from),
  foreign key (property_id, organization_id) references property (id, organization_id),
  foreign key (reservation_id, organization_id) references reservation (id, organization_id)
);
create unique index date_change_request_pending on date_change_request (reservation_id) where status = 'pending';

alter table date_change_request enable row level security;
alter table date_change_request force row level security;
create policy date_change_request_isolation on date_change_request
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update on date_change_request to app;

-- +goose Down
drop table date_change_request;
alter table maintenance_ticket drop column reservation_id;

-- +goose Up
-- One month of a long stay: what is billed together and when it is due.
create table billing_period (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  reservation_id uuid not null,
  folio_id uuid not null,
  seq int not null check (seq > 0),
  period daterange not null check (not isempty(period)),
  due_on date not null,
  status text not null default 'upcoming' check (status in ('upcoming', 'draft', 'open', 'void', 'issued')),
  rent bigint not null,
  unique (id, organization_id),
  unique (reservation_id, seq),
  -- Deferred, because a rebuild moves periods one row at a time.
  exclude using gist (reservation_id with =, period with &&) where (status <> 'void') deferrable initially deferred,
  foreign key (reservation_id, organization_id) references reservation (id, organization_id) on delete cascade,
  foreign key (folio_id, organization_id) references folio (id, organization_id) on delete cascade
);

-- A room or tax line of a long stay belongs to a period. period_to is its last night, night its first.
alter table folio_line add column billing_period_id uuid, add column period_to date,
  add foreign key (billing_period_id, organization_id) references billing_period (id, organization_id);

-- The day a written agreement to stay was filed. Some taxes stop from that day.
alter table long_stay add column agreement_on date;

alter table billing_period enable row level security;
alter table billing_period force row level security;
create policy billing_period_isolation on billing_period
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update on billing_period to app;

-- +goose Down
alter table long_stay drop column agreement_on;
alter table folio_line drop column billing_period_id, drop column period_to;
drop table billing_period;

-- +goose Up
-- A cash count at the end of a front desk shift. The shift is the start time of a duty shift ("06:00").
-- The next shift opens with this count, and cash_net lets the next expected figure start from here.
create table shift_count (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  day date not null,
  shift text not null check (shift ~ '^[0-2][0-9]:[0-5][0-9]$'),
  opening bigint not null check (opening >= 0),
  expected bigint not null,
  counted bigint not null check (counted >= 0),
  cash_net bigint not null,
  note text not null default '',
  counted_by uuid references app_user (id),
  counted_at timestamptz not null,
  unique (property_id, day, shift),
  foreign key (property_id, organization_id) references property (id, organization_id)
);
alter table shift_count enable row level security;
alter table shift_count force row level security;
create policy shift_count_isolation on shift_count
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert on shift_count to app;

-- +goose Down
drop table shift_count;

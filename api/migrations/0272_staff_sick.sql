-- +goose Up
-- A cleaner the manager marked off sick for a day, from a minute of that day (0 = the whole day).
create table staff_sick (
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  user_id uuid not null references app_user (id),
  day date not null,
  from_minute smallint not null default 0 check (from_minute >= 0 and from_minute < 1440),
  created_by uuid references app_user (id),
  created_at timestamptz not null default now(),
  primary key (property_id, user_id, day),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

alter table staff_sick enable row level security;
alter table staff_sick force row level security;
create policy staff_sick_isolation on staff_sick
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update, delete on staff_sick to app;

-- +goose Down
drop table staff_sick;

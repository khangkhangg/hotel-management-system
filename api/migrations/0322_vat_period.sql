-- +goose Up
-- A VAT rate that replaces the hotel's usual one for a run of nights, such as Tet. Both ends are nights of the stay.
create table vat_period (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null references property (id),
  from_date date not null,
  to_date date not null,
  percent int not null check (percent between 0 and 100),
  check (from_date <= to_date)
);
create index vat_period_property on vat_period (property_id, from_date);
alter table vat_period enable row level security;
alter table vat_period force row level security;
create policy vat_period_isolation on vat_period
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update, delete on vat_period to app;

-- +goose Down
drop table vat_period;

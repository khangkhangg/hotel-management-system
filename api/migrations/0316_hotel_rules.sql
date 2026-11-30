-- +goose Up
-- The country pack a hotel follows and its VAT. Only the owner reads or sets it.
create table hotel_rules (
  property_id uuid primary key,
  organization_id uuid not null references organization (id),
  country char(2) not null check (country ~ '^[A-Z]{2}$'),
  vat_percent int not null check (vat_percent between 0 and 100),
  foreign key (property_id, organization_id) references property (id, organization_id) on delete cascade
);
alter table hotel_rules enable row level security;
alter table hotel_rules force row level security;
create policy hotel_rules_isolation on hotel_rules
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update, delete on hotel_rules to app;

-- +goose Down
drop table hotel_rules;

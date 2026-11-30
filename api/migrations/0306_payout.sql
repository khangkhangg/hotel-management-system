-- +goose Up
-- One line of a provider settlement report: what the provider sent (or will send) to the bank for
-- one day of card payments, or a commission bill from a booking channel. Amounts are in the smallest unit.
create table payout (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  provider text not null check (btrim(provider) <> ''),
  currency text not null,
  kind text not null default 'payout' check (kind in ('payout', 'commission')),
  reference text not null check (btrim(reference) <> ''),
  for_date date not null,
  expected_on date not null,
  paid_on date,
  amount bigint not null check (amount >= 0),
  fee bigint not null default 0 check (fee >= 0),
  created_at timestamptz not null default now(),
  foreign key (property_id, organization_id) references property (id, organization_id),
  unique (property_id, provider, reference)
);
create index payout_property_idx on payout (property_id, for_date);
alter table payout enable row level security;
alter table payout force row level security;
create policy payout_isolation on payout
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update on payout to app;

-- +goose Down
drop table payout;

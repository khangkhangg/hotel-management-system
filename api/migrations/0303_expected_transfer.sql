-- +goose Up
-- A bank transfer the hotel is waiting for. A payment whose note holds the reference settles it.
create table expected_transfer (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  reservation_id uuid not null,
  amount bigint not null check (amount > 0),
  reference text not null check (btrim(reference) <> ''),
  due date not null,
  status text not null default 'waiting' check (status in ('waiting', 'matched')),
  payment_id uuid,
  created_at timestamptz not null,
  foreign key (property_id, organization_id) references property (id, organization_id),
  foreign key (reservation_id, organization_id) references reservation (id, organization_id),
  foreign key (payment_id, organization_id) references payment (id, organization_id)
);
create index expected_transfer_property_idx on expected_transfer (property_id, status);
alter table expected_transfer enable row level security;
alter table expected_transfer force row level security;
create policy expected_transfer_isolation on expected_transfer
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update on expected_transfer to app;

-- +goose Down
drop table expected_transfer;

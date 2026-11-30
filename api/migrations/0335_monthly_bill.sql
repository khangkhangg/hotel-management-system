-- +goose Up
-- A built bill has its own bank reference. issued_at is when the desk sent it to the guest.
alter table billing_period add column reference text, add column issued_at timestamptz,
  add column meters_missing boolean not null default false;
create unique index billing_period_reference_idx on billing_period (organization_id, reference);

-- The reading that ends a meter line. Unique, so no use is charged twice.
alter table folio_line add column meter_reading_id uuid unique,
  add foreign key (meter_reading_id, organization_id) references meter_reading (id, organization_id);

-- +goose Down
alter table folio_line drop column meter_reading_id;
alter table billing_period drop column reference, drop column issued_at, drop column meters_missing;

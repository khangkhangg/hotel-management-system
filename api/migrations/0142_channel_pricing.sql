-- +goose Up
-- Who a hotel sells through, and what each seller pays and charges. Rules are basis points
-- (1200 is 12%); money is never stored here, only worked out from the base price.
create table sales_channel (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  name text not null check (btrim(name) <> ''),
  kind text not null check (kind in ('direct', 'booking_site', 'tour_agency', 'corporate', 'other')),
  price_rule_kind text not null default 'percent' check (price_rule_kind in ('percent', 'net')),
  price_rule_value integer not null default 0 check (price_rule_value between 0 and 10000),
  commission_bp integer not null default 0 check (commission_bp between 0 and 10000),
  allotment_per_night integer check (allotment_per_night >= 0),
  active boolean not null default true,
  valid_from date,
  valid_to date,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  foreign key (property_id, organization_id) references property (id, organization_id),
  check (valid_from is null or valid_to is null or valid_from <= valid_to)
);

-- +goose StatementBegin
do $$ begin
  alter table sales_channel enable row level security;
  alter table sales_channel force row level security;
  create policy sales_channel_isolation on sales_channel
    using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
    with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
  grant select, insert, update, delete on sales_channel to app;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table sales_channel;

-- +goose Up
-- Holidays move guests around, so the forecast looks at them. Shared by every hotel of a
-- country, so there is no organization here. Tet dates are the ones announced for the year.
create table holiday (
  id uuid primary key default gen_random_uuid(),
  country text not null check (country ~ '^[A-Z]{2}$'),
  name text not null check (btrim(name) <> ''),
  starts_on date not null,
  ends_on date not null,
  check (ends_on >= starts_on),
  unique (country, name, starts_on)
);
insert into holiday (country, name, starts_on, ends_on) values
  ('VN', 'Tet', '2025-01-28', '2025-02-03'),
  ('VN', 'Tet', '2026-02-14', '2026-02-22'),
  ('VN', 'Tet', '2027-02-05', '2027-02-09');
grant select on holiday to app;

-- One row for each month a hotel has been forecast. first_* is the frozen copy made the
-- first time the month was forecast: it is never changed, so the target stays the target.
-- last_* follows the latest numbers.
create table forecast_month (
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  month date not null check (extract(day from month) = 1),
  first_amount bigint not null,
  first_made_on date not null,
  last_amount bigint not null,
  last_low bigint not null,
  last_high bigint not null,
  updated_at timestamptz not null default now(),
  primary key (property_id, month),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- +goose StatementBegin
do $$ begin
  alter table forecast_month enable row level security;
  alter table forecast_month force row level security;
  create policy forecast_month_isolation on forecast_month
    using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
    with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
  grant select, insert, update on forecast_month to app;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table forecast_month;
drop table holiday;

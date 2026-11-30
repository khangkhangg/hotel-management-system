-- +goose Up
create table meter (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  room_id uuid not null,
  kind text not null check (kind in ('electricity', 'water')),
  unique (id, organization_id),
  unique (room_id, kind),
  foreign key (room_id, organization_id) references room (id, organization_id) on delete cascade
);

-- One reading a day. A replaced meter keeps the old meter's last figure, and value is where the new one starts.
create table meter_reading (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  meter_id uuid not null,
  read_on date not null,
  value numeric(12, 2) not null check (value >= 0),
  replaced boolean not null default false,
  old_final numeric(12, 2),
  taken_by uuid not null references app_user (id),
  taken_at timestamptz not null,
  unique (id, organization_id),
  unique (meter_id, read_on),
  check (replaced = (old_final is not null)),
  foreign key (meter_id, organization_id) references meter (id, organization_id) on delete cascade
);

-- The price of one unit from a day on, in thousandths of the smallest currency unit. Old prices stay.
create table tariff (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  meter_kind text not null check (meter_kind in ('electricity', 'water')),
  effective_from date not null,
  price_milli bigint not null check (price_milli > 0),
  unique (id, organization_id),
  unique (property_id, meter_kind, effective_from),
  foreign key (property_id, organization_id) references property (id, organization_id) on delete cascade
);

alter table housekeeping_task drop constraint housekeeping_task_kind_check;
alter table housekeeping_task add constraint housekeeping_task_kind_check check (kind in ('checkout_clean', 'stayover', 'inspection', 'other', 'meter_read'));

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['meter', 'meter_reading', 'tariff'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format('create policy %I on %I using (organization_id = nullif(current_setting(''app.org_id'', true), '''')::uuid) with check (organization_id = nullif(current_setting(''app.org_id'', true), '''')::uuid)', t || '_isolation', t);
    execute format('grant select, insert, update on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
delete from housekeeping_task where kind = 'meter_read';
alter table housekeeping_task drop constraint housekeeping_task_kind_check;
alter table housekeeping_task add constraint housekeeping_task_kind_check check (kind in ('checkout_clean', 'stayover', 'inspection', 'other'));
drop table tariff, meter_reading, meter;

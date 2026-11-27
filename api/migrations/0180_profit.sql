-- +goose Up
-- What the owner knows about costs, so the profit report can work out profit (spec Profit).
-- Money is an integer in the smallest unit of the property's currency.
create table profit_setting (
  property_id uuid primary key,
  organization_id uuid not null references organization (id),
  staff_target_bp integer not null default 0 check (staff_target_bp between 0 and 10000),
  extras_cost_bp integer not null default 0 check (extras_cost_bp between 0 and 10000),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- Cost of one occupied night, per room type.
create table profit_room_cost (
  property_id uuid not null,
  room_type_id uuid not null,
  organization_id uuid not null references organization (id),
  cost bigint not null check (cost >= 0),
  primary key (property_id, room_type_id),
  foreign key (room_type_id, organization_id) references room_type (id, organization_id)
);

-- Pay per hour for one person. Only the owner ever reads this table's rows.
create table profit_pay_rate (
  property_id uuid not null,
  user_id uuid not null references app_user (id),
  organization_id uuid not null references organization (id),
  rate bigint not null check (rate > 0),
  primary key (property_id, user_id),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- A cost per month (rent, utilities), spread over the days of a period.
create table profit_fixed_cost (
  id uuid primary key,
  property_id uuid not null,
  organization_id uuid not null references organization (id),
  name text not null check (btrim(name) <> ''),
  monthly bigint not null check (monthly >= 0),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- +goose StatementBegin
do $$ declare t text;
begin
  foreach t in array array['profit_setting', 'profit_room_cost', 'profit_pay_rate', 'profit_fixed_cost'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
      with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
    execute format('grant select, insert, update, delete on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table profit_fixed_cost, profit_pay_rate, profit_room_cost, profit_setting;

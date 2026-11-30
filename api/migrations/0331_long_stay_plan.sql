-- +goose Up
-- The terms of a long stay rate plan. A rate plan with a row here is a long stay plan and needs no nightly rates.
create table long_stay_plan (
  rate_plan_id uuid primary key,
  organization_id uuid not null references organization (id),
  model text not null check (model in ('all_in', 'mini_apartment')),
  monthly_rent bigint not null check (monthly_rent >= 900), -- lower rents could round a night below zero
  bill_on text not null default 'anniversary' check (bill_on in ('anniversary', 'calendar_month')),
  due_days int not null default 0 check (due_days >= 0),
  cleaning_fee bigint not null default 0 check (cleaning_fee >= 0),
  deposit bigint not null default 0 check (deposit >= 0),
  deposit_months int not null default 0 check (deposit_months >= 0), -- above zero, the deposit is this many months of rent
  clean_every_days int not null default 0 check (clean_every_days >= 0),
  clean_visit_price bigint not null default 0 check (clean_visit_price >= 0),
  includes text not null default '',
  foreign key (rate_plan_id, organization_id) references rate_plan (id, organization_id) on delete cascade
);

-- The terms a stay was booked on, copied so a later plan or rule change never rewrites it.
create table long_stay (
  reservation_id uuid primary key,
  organization_id uuid not null references organization (id),
  plan_id uuid not null,
  model text not null check (model in ('all_in', 'mini_apartment')),
  monthly_rent bigint not null check (monthly_rent >= 900),
  part_period text not null,
  min_nights int not null,
  max_nights int not null,
  bill_on text not null,
  due_days int not null,
  cleaning_fee bigint not null,
  deposit bigint not null,
  notice_days int not null,
  grace_days int not null,
  late_fee_flat bigint not null,
  late_fee_percent int not null,
  clean_every_days int not null,
  clean_visit_price bigint not null,
  includes text not null,
  ends_on date, -- set when the guest gives notice
  foreign key (reservation_id, organization_id) references reservation (id, organization_id) on delete cascade,
  foreign key (plan_id, organization_id) references rate_plan (id, organization_id)
);

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['long_stay_plan', 'long_stay'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format('create policy %I on %I using (organization_id = nullif(current_setting(''app.org_id'', true), '''')::uuid) with check (organization_id = nullif(current_setting(''app.org_id'', true), '''')::uuid)', t || '_isolation', t);
    execute format('grant select, insert, update on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table long_stay;
drop table long_stay_plan;

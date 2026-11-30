-- +goose Up
-- A charge on every bill of a long stay. The price is copied, like every price.
create table recurring_charge (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  reservation_id uuid not null,
  extra_id uuid references extra (id), -- set when it came from the catalog, for the extras report
  description text not null,
  quantity int not null check (quantity > 0),
  unit_price bigint not null check (unit_price > 0),
  unit_cost bigint not null default 0,
  commission_bp bigint not null default 0,
  from_date date, -- null means from the first month
  to_date date,   -- months that start after this day are not charged
  created_at timestamptz not null default now(),
  unique (id, organization_id),
  foreign key (reservation_id, organization_id) references reservation (id, organization_id) on delete cascade
);

alter table folio_line add column recurring_charge_id uuid;
alter table folio_line add foreign key (recurring_charge_id, organization_id) references recurring_charge (id, organization_id);
-- One line per charge and month, so a bill worked out twice charges once.
create unique index folio_line_recurring_idx on folio_line (billing_period_id, recurring_charge_id);

-- The monthly lines of an itemized plan: [{name, price, optional}].
alter table long_stay_plan add column monthly_extras jsonb not null default '[]';

alter table extra drop constraint extra_unit_check;
alter table extra add constraint extra_unit_check check (unit in ('each', 'per_night', 'per_person', 'per_person_night', 'per_month'));

alter table recurring_charge enable row level security;
alter table recurring_charge force row level security;
create policy recurring_charge_isolation on recurring_charge
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update on recurring_charge to app;

-- +goose Down
alter table extra drop constraint extra_unit_check;
alter table extra add constraint extra_unit_check check (unit in ('each', 'per_night', 'per_person', 'per_person_night'));
alter table long_stay_plan drop column monthly_extras;
alter table folio_line drop column recurring_charge_id;
drop table recurring_charge;

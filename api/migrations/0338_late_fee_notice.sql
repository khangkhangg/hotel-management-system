-- +goose Up
-- The cancel terms are copied at booking, like every other term of a long stay.
alter table long_stay add column free_cancel_days int not null default 7,
  add column late_cancel_cost text not null default 'first_month' check (late_cancel_cost in ('first_month', 'whole_stay', 'nothing'));

-- One late fee per month. The reminder marks make each reminder go out once.
alter table billing_period add column late_fee_line_id uuid unique references folio_line (id),
  add column reminded_before timestamptz, add column reminded_after timestamptz;

-- A request to take a late fee off a bill, decided by a role the long stay rules name.
create table late_fee_waiver (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  billing_period_id uuid not null,
  amount bigint not null check (amount > 0),
  reason text not null check (btrim(reason) <> ''),
  status text not null check (status in ('pending', 'approved', 'rejected')),
  requested_by uuid not null references app_user (id),
  decided_by uuid references app_user (id),
  created_at timestamptz not null,
  decided_at timestamptz,
  unique (id, organization_id),
  foreign key (billing_period_id, organization_id) references billing_period (id, organization_id) on delete cascade
);
create unique index late_fee_waiver_one_idx on late_fee_waiver (billing_period_id) where status <> 'rejected';

alter table late_fee_waiver enable row level security;
alter table late_fee_waiver force row level security;
create policy late_fee_waiver_isolation on late_fee_waiver
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update on late_fee_waiver to app;

-- 'release' takes applied money back into the deposit when the bill it paid has shrunk. No money moves.
alter table deposit_entry drop constraint deposit_entry_kind_check, drop constraint deposit_entry_check;
alter table deposit_entry add constraint deposit_entry_kind_check check (kind in ('hold', 'apply', 'refund', 'release')),
  add constraint deposit_entry_check check ((kind in ('refund', 'release')) = (refund_id is not null));

-- +goose Down
alter table deposit_entry drop constraint deposit_entry_kind_check, drop constraint deposit_entry_check;
alter table deposit_entry add constraint deposit_entry_kind_check check (kind in ('hold', 'apply', 'refund')),
  add constraint deposit_entry_check check ((kind = 'refund') = (refund_id is not null));
drop table late_fee_waiver;
alter table billing_period drop column late_fee_line_id, drop column reminded_before, drop column reminded_after;
alter table long_stay drop column free_cancel_days, drop column late_cancel_cost;

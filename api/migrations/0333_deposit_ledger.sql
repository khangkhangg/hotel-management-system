-- +goose Up
-- A deposit is money held, not money paid: its payments never count towards the folio.
alter table payment add column purpose text not null default 'stay' check (purpose in ('stay', 'deposit'));
-- 'deposit' is the way a held deposit pays a bill. No money moves.
alter table payment drop constraint payment_method_check;
alter table payment add constraint payment_method_check check (method in ('cash', 'card_terminal', 'bank_transfer', 'other', 'card_online', 'deposit'));

-- The deposit ledger. Rows are only added. A refund entry counts while its refund is waiting or done.
create table deposit_entry (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  reservation_id uuid not null,
  kind text not null check (kind in ('hold', 'apply', 'refund')),
  amount bigint not null check (amount > 0),
  payment_id uuid not null,
  refund_id uuid,
  reason text not null default '',
  by uuid references app_user (id),
  created_at timestamptz not null,
  unique (id, organization_id),
  check ((kind = 'refund') = (refund_id is not null)),
  foreign key (reservation_id, organization_id) references reservation (id, organization_id),
  foreign key (payment_id, organization_id) references payment (id, organization_id),
  foreign key (refund_id, organization_id) references refund (id, organization_id)
);
create index deposit_entry_reservation_idx on deposit_entry (reservation_id);

alter table deposit_entry enable row level security;
alter table deposit_entry force row level security;
create policy deposit_entry_isolation on deposit_entry
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert on deposit_entry to app;

-- +goose Down
drop table deposit_entry;
alter table payment drop constraint payment_method_check;
alter table payment add constraint payment_method_check check (method in ('cash', 'card_terminal', 'bank_transfer', 'other', 'card_online'));
alter table payment drop column purpose;

-- +goose Up
-- The hotel's check-out cut-off and the fee for leaving after it (0 means no fee), and the end-of-day close.
alter table property add column checkout_cutoff time not null default '12:00';
alter table property add column late_checkout_fee bigint not null default 0 check (late_checkout_fee >= 0);

-- One row per closed day. Taking a payment on a closed day needs a manager to delete the row first.
create table day_close (
  property_id uuid not null,
  organization_id uuid not null references organization (id),
  day date not null,
  expected_cash bigint not null,
  counted_cash bigint not null check (counted_cash >= 0),
  note text not null default '',
  closed_by uuid references app_user (id),
  closed_at timestamptz not null,
  primary key (property_id, day),
  foreign key (property_id, organization_id) references property (id, organization_id)
);
alter table day_close enable row level security;
alter table day_close force row level security;
create policy day_close_isolation on day_close using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, delete on day_close to app;

-- +goose Down
drop table day_close;
alter table property drop column late_checkout_fee;
alter table property drop column checkout_cutoff;

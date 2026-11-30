-- +goose Up
-- Hourly pay is the owner's number: only the owner-only pay route reads or writes this table.
create table staff_pay (
  user_id uuid not null references app_user (id),
  organization_id uuid not null references organization (id),
  hourly_pay bigint not null check (hourly_pay >= 0),
  primary key (user_id, organization_id)
);
alter table staff_pay enable row level security;
alter table staff_pay force row level security;
create policy staff_pay_isolation on staff_pay
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update, delete on staff_pay to app;

-- +goose Down
drop table staff_pay;

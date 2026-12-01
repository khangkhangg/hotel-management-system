-- +goose Up
-- The food budget and what needs approval (room packages plan, task 16). A hotel with no row follows its
-- country pack. Money is in the smallest unit, and null is "not checked" or "Off".
create table food_budget (
  property_id uuid primary key,
  organization_id uuid not null references organization (id),
  period text not null check (period in ('week', 'month')),
  amount bigint check (amount >= 0),
  answer_hours integer not null check (answer_hours between 1 and 720),
  owner_stand_in uuid references app_user (id), -- takes over the owner's unanswered requests
  manager_stand_in uuid references app_user (id),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

create table approval_rule (
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  kind text not null check (kind in ('over_budget', 'within_budget', 'large_order', 'discount', 'dish_cost', 'margin')),
  approver text not null check (approver in ('owner', 'manager')),
  week_limit bigint check (week_limit >= 0),
  month_limit bigint check (month_limit >= 0),
  week_portions bigint check (week_portions >= 0),
  month_portions bigint check (month_portions >= 0),
  percent bigint check (percent between 0 and 100),
  primary key (property_id, kind),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['food_budget', 'approval_rule'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
      with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
    execute format('grant select, insert, update on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table approval_rule, food_budget;

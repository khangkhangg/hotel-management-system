-- +goose Up
-- Leave is one record, owned by duty and read by the schedule. The phone ask table folds into schedule_leave.
alter table schedule_leave add column half_day boolean not null default false;

insert into schedule_leave (id, organization_id, property_id, user_id, first_day, last_day, note, state, half_day, created_at)
select id, organization_id, property_id, user_id, day, day, reason,
       case state when 'approved' then 'approved' when 'declined' then 'declined' else 'asked' end, half_day, created_at
from duty_leave_ask where state <> 'withdrawn';

drop table duty_leave_ask;

-- +goose Down
create table duty_leave_ask (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  user_id uuid not null references app_user (id),
  day date not null,
  half_day boolean not null default false,
  reason text not null default '',
  state text not null default 'pending' check (state in ('pending', 'approved', 'declined', 'withdrawn')),
  created_at timestamptz not null default now(),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

insert into duty_leave_ask (id, organization_id, property_id, user_id, day, half_day, reason, state, created_at)
select id, organization_id, property_id, user_id, first_day, half_day, note,
       case state when 'asked' then 'pending' else state end, created_at
from schedule_leave;

alter table schedule_leave drop column half_day;

-- +goose StatementBegin
do $$ begin
  alter table duty_leave_ask enable row level security;
  alter table duty_leave_ask force row level security;
  execute $p$create policy duty_leave_ask_isolation on duty_leave_ask using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
    with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$;
  grant select, insert, update, delete on duty_leave_ask to app;
end $$;
-- +goose StatementEnd

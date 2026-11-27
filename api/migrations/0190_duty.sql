-- +goose Up
-- Who is working now (spec team-duty-triage-rooms, part 1). One open shift per person.
create table duty_shift (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  user_id uuid not null references app_user (id),
  started_at timestamptz not null,
  planned_end timestamptz not null,
  break_started_at timestamptz,
  break_seconds integer not null default 0 check (break_seconds >= 0),
  ended_at timestamptz,
  end_kind text check (end_kind in ('manual', 'auto_closed', 'corrected')),
  handover_note text not null default '',
  correction_note text not null default '',
  corrected_by uuid references app_user (id),
  created_at timestamptz not null default now(),
  foreign key (property_id, organization_id) references property (id, organization_id),
  check (ended_at is null or ended_at >= started_at)
);
create unique index duty_shift_one_open on duty_shift (user_id) where ended_at is null;
create index duty_shift_property_idx on duty_shift (property_id, started_at);

-- Phone, languages, skills and the desk PIN of a person. The PIN is only ever stored hashed.
create table duty_staff (
  organization_id uuid not null references organization (id),
  user_id uuid not null references app_user (id),
  phone text not null default '',
  languages text[] not null default '{}',
  skills text[] not null default '{}',
  pin_hash text not null default '',
  pin_failed integer not null default 0,
  pin_locked_until timestamptz,
  primary key (organization_id, user_id)
);

-- Labour rules per property and country. They only warn and are off by default.
create table duty_labour_rule (
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  country char(2) not null default 'VN' check (country ~ '^[A-Z]{2}$'),
  enabled boolean not null default false,
  max_shift_minutes integer not null default 600 check (max_shift_minutes > 0),
  min_break_minutes integer not null default 30 check (min_break_minutes >= 0),
  min_rest_minutes integer not null default 660 check (min_rest_minutes >= 0),
  primary key (organization_id, property_id),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- A leave ask sent from the phone. The schedule unit decides it.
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

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['duty_shift', 'duty_staff', 'duty_labour_rule', 'duty_leave_ask'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format('create policy %I on %I using (organization_id = nullif(current_setting(''app.org_id'', true), '''')::uuid) with check (organization_id = nullif(current_setting(''app.org_id'', true), '''')::uuid)', t || '_isolation', t);
    execute format('grant select, insert, update, delete on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table duty_leave_ask;
drop table duty_labour_rule;
drop table duty_staff;
drop table duty_shift;

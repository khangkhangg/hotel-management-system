-- +goose Up
-- The staff schedule: who works when, what each day needs, leave and swaps. Drafts live in
-- schedule_shift; staff only ever read the copy frozen in schedule_week when a week is published.
create table schedule_setting (
  property_id uuid primary key,
  organization_id uuid not null references organization (id),
  budget_minutes integer not null default 0 check (budget_minutes >= 0), -- staff hours a week the owner plans for
  night_user_id uuid references app_user (id), -- who carries the on-call phone from 22:00 to 06:00
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- One row per person who can be scheduled at a property. Only existing members are scheduled.
create table schedule_person (
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  user_id uuid not null references app_user (id),
  team text not null check (team in ('housekeeping', 'front_desk')),
  kind text not null default 'full' check (kind in ('full', 'part', 'casual')),
  label text not null default '',
  max_week_minutes integer not null default 2880 check (max_week_minutes >= 0),
  free_days smallint[] not null default '{}', -- ISO weekdays a casual can be offered work
  primary key (property_id, user_id),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

create table schedule_shift (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  user_id uuid references app_user (id), -- null: an open shift nobody has taken
  day date not null,
  start_minute integer not null check (start_minute >= 0 and start_minute < 1440),
  end_minute integer not null check (end_minute > start_minute and end_minute <= 1440),
  team text not null check (team in ('housekeeping', 'front_desk')),
  created_at timestamptz not null default now(),
  foreign key (property_id, organization_id) references property (id, organization_id)
);
create index schedule_shift_day on schedule_shift (property_id, day);

-- A day's need set by hand. When a day has rows here they replace the need worked out from bookings.
create table schedule_need (
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  day date not null,
  team text not null check (team in ('housekeeping', 'front_desk')),
  start_minute integer not null check (start_minute >= 0 and start_minute < 1440),
  end_minute integer not null check (end_minute > start_minute and end_minute <= 1440),
  people integer not null check (people > 0),
  primary key (property_id, day, team, start_minute),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

create table schedule_clean_minutes (
  organization_id uuid not null references organization (id),
  room_type_id uuid primary key,
  minutes integer not null check (minutes > 0 and minutes <= 240),
  foreign key (room_type_id, organization_id) references room_type (id, organization_id)
);

create table schedule_week (
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  week_start date not null,
  published_at timestamptz not null,
  published_by uuid not null references app_user (id),
  shifts jsonb not null default '[]', -- the copy staff see
  primary key (property_id, week_start),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

create table schedule_leave (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  user_id uuid not null references app_user (id),
  first_day date not null,
  last_day date not null check (last_day >= first_day),
  note text not null default '',
  state text not null default 'asked' check (state in ('asked', 'approved', 'declined')),
  cover_user_id uuid references app_user (id),
  decided_by uuid references app_user (id),
  decided_at timestamptz,
  created_at timestamptz not null default now(),
  foreign key (property_id, organization_id) references property (id, organization_id)
);
create index schedule_leave_days on schedule_leave (property_id, first_day);

-- A swap needs both people, then a manager: asked, accepted by the other person, then approved.
create table schedule_swap (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  shift_id uuid not null references schedule_shift (id) on delete cascade,
  from_user_id uuid not null references app_user (id),
  to_user_id uuid not null references app_user (id),
  state text not null default 'asked' check (state in ('asked', 'accepted', 'approved', 'declined')),
  created_at timestamptz not null default now(),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['schedule_setting', 'schedule_person', 'schedule_shift', 'schedule_need',
    'schedule_clean_minutes', 'schedule_week', 'schedule_leave', 'schedule_swap'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format($p$create policy %I on %I
      using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
      with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
    execute format('grant select, insert, update, delete on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table schedule_swap;
drop table schedule_leave;
drop table schedule_week;
drop table schedule_clean_minutes;
drop table schedule_need;
drop table schedule_shift;
drop table schedule_person;
drop table schedule_setting;

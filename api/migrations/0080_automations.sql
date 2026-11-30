-- +goose Up
-- Switchable automatic actions (no-show after the cut-off, room-ready message, review request).
-- Everything is off until a manager switches it on. A run row stops an action from happening twice
-- for one booking, so an undone action does not come back.
create table automation_setting (
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  kind text not null check (kind in ('no_show', 'room_ready', 'review_request')),
  enabled boolean not null default false,
  cutoff text not null default '18:00' check (cutoff ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
  updated_at timestamptz not null,
  primary key (property_id, kind),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

create table automation_run (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  kind text not null check (kind in ('no_show', 'room_ready', 'review_request')),
  reservation_id uuid not null,
  ran_at timestamptz not null,
  unique (kind, reservation_id),
  foreign key (property_id, organization_id) references property (id, organization_id),
  foreign key (reservation_id, organization_id) references reservation (id, organization_id)
);

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['automation_setting', 'automation_run'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
      with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
    execute format('grant select, insert, update, delete on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd

-- Undoing an automatic message takes it back out of the booking's thread.
grant delete on guest_message to app;

-- +goose Down
revoke delete on guest_message from app;
drop table automation_run, automation_setting;

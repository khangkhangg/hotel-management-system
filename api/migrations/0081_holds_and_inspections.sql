-- +goose Up
-- A room can be on do not disturb or refuse service for one day. It is its own table, so the room's
-- clean/dirty status and everything that reads it stay as they are.
create table room_hold (
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  room_id uuid not null,
  date date not null,
  hold text not null check (hold in ('dnd', 'refused')),
  reason text not null default '' check (char_length(reason) <= 200),
  set_by uuid references app_user (id),
  created_at timestamptz not null,
  primary key (room_id, date),
  foreign key (room_id, organization_id) references room (id, organization_id),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- The checklist result of one inspection: which fixed items failed (none when it passed).
create table room_inspection (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  room_id uuid not null,
  inspector uuid references app_user (id),
  passed boolean not null,
  failed text[] not null default '{}',
  note text not null default '' check (char_length(note) <= 500),
  created_at timestamptz not null,
  foreign key (room_id, organization_id) references room (id, organization_id),
  foreign key (property_id, organization_id) references property (id, organization_id)
);
create index room_inspection_room_idx on room_inspection (room_id, created_at desc);

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['room_hold', 'room_inspection'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
      with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
    execute format('grant select, insert, update, delete on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table room_inspection, room_hold;

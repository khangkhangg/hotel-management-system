-- +goose Up
-- Who has a waiting item, when it is due and how it ranks. Items themselves stay in their own tables.
create table work_item_state (
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  kind text not null, -- the list of kinds lives in code (workitems.Kinds), so it is written in one place
  subject_id uuid not null,
  owner_id uuid references app_user (id),
  claimed_at timestamptz,
  due_at timestamptz,
  priority smallint not null default 0,
  escalated smallint not null default 0,
  updated_at timestamptz not null default now(),
  primary key (property_id, kind, subject_id),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

alter table work_item_state enable row level security;
alter table work_item_state force row level security;
create policy work_item_state_isolation on work_item_state
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update, delete on work_item_state to app;

-- Which room the manager asked to have cleaned first.
create table room_order (
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  room_id uuid not null,
  first boolean not null,
  updated_at timestamptz not null default now(),
  primary key (property_id, room_id),
  foreign key (property_id, organization_id) references property (id, organization_id),
  foreign key (room_id, organization_id) references room (id, organization_id)
);
alter table room_order enable row level security;
alter table room_order force row level security;
create policy room_order_isolation on room_order
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update, delete on room_order to app;

-- +goose Down
drop table room_order;
drop table work_item_state;

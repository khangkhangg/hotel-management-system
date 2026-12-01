-- +goose Up
-- What was put on the table, 1 row for each room and dish of a meal (room packages plan, task 12).
-- A room nobody ticked has no row, so it stays "not recorded".
create table meal_served (
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	reservation_id uuid not null,
	date date not null,
	slot text not null check (slot in ('breakfast', 'lunch', 'dinner')),
	room text not null, -- the room number when ticked, empty when no room was given yet
	dish_id uuid not null,
	portions integer not null check (portions between 0 and 100000),
	no_show boolean not null default false,
	served_by uuid not null references app_user (id),
	served_at timestamptz not null,
	primary key (reservation_id, date, slot, room, dish_id),
	foreign key (property_id, organization_id) references property (id, organization_id),
	foreign key (reservation_id, organization_id) references reservation (id, organization_id),
	foreign key (dish_id, organization_id) references dish (id, organization_id)
);
create index meal_served_day_idx on meal_served (property_id, date, slot);

create table meal_close (
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	date date not null,
	slot text not null check (slot in ('breakfast', 'lunch', 'dinner')),
	kind text not null check (kind in ('counted', 'as_booked')), -- as_booked is an estimate
	walk_ins integer not null check (walk_ins between 0 and 100000),
	left_over integer check (left_over between 0 and 100000),
	closed_by uuid not null references app_user (id),
	closed_at timestamptz not null,
	primary key (property_id, date, slot),
	unique (property_id, date, slot, organization_id),
	foreign key (property_id, organization_id) references property (id, organization_id)
);

create table meal_close_dish (
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	date date not null,
	slot text not null,
	dish_id uuid not null,
	included integer not null,
	ordered integer not null,
	served integer not null check (served between 0 and 100000),
	primary key (property_id, date, slot, dish_id),
	foreign key (property_id, date, slot, organization_id) references meal_close (property_id, date, slot, organization_id),
	foreign key (dish_id, organization_id) references dish (id, organization_id)
);

alter table meal_served enable row level security;
alter table meal_served force row level security;
create policy meal_served_isolation on meal_served using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
	with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
alter table meal_close enable row level security;
alter table meal_close force row level security;
create policy meal_close_isolation on meal_close using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
	with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
alter table meal_close_dish enable row level security;
alter table meal_close_dish force row level security;
create policy meal_close_dish_isolation on meal_close_dish using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
	with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
-- undo takes a tick back, but a closed meal is kept as it was saved
grant select, insert, delete on meal_served to app;
grant select, insert on meal_close, meal_close_dish to app;

-- +goose Down
drop table meal_close_dish;
drop table meal_close;
drop table meal_served;

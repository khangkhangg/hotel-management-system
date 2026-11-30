-- +goose Up
-- Packages are extras with parts (room packages plan, task 4). A plain extra keeps an empty category.
alter table extra
	add unique (id, organization_id),
	add column category text not null default '' check (category in ('', 'breakfast', 'in_room', 'dining', 'lunch', 'birthday', 'anniversary', 'other')),
	add column price_model text not null default '' check (price_model in ('', 'included', 'person_night', 'order', 'stay')),
	add column meal_slot text not null default '' check (meal_slot in ('', 'breakfast', 'lunch', 'dinner')),
	add column cutoff_hours integer check (cutoff_hours between 0 and 168), -- null follows the meal time
	add column notice_hours integer check (notice_hours between 0 and 720),
	add column description text not null default '',
	add column photo bytea,
	add column photo_type text;
-- An included package has no price of its own; the API keeps every other price above 0.
alter table extra drop constraint extra_price_check;
alter table extra add constraint extra_price_check check (price >= 0);

-- No rows means the package is sold to all rooms.
create table extra_scope (
	organization_id uuid not null references organization (id),
	extra_id uuid not null,
	room_type_id uuid,
	room_id uuid,
	check (num_nonnulls(room_type_id, room_id) = 1),
	unique nulls not distinct (extra_id, room_type_id, room_id),
	foreign key (extra_id, organization_id) references extra (id, organization_id),
	foreign key (room_type_id, organization_id) references room_type (id, organization_id),
	foreign key (room_id, organization_id) references room (id, organization_id)
);

-- A part is a dish or a named item with its cost. Parts with the same choice above 0 are "pick 1 of".
create table package_part (
	organization_id uuid not null references organization (id),
	extra_id uuid not null,
	position integer not null,
	dish_id uuid,
	item_name text check (btrim(item_name) <> ''),
	item_cost bigint check (item_cost between 0 and 1000000000),
	quantity integer not null check (quantity between 1 and 1000),
	day text not null check (day in ('arrival', 'every', 'chosen')),
	choice integer not null check (choice >= 0),
	is_default boolean not null,
	price_share integer not null check (price_share between 0 and 100),
	vat_percent integer check (vat_percent between 0 and 100), -- null is the hotel's rate
	check ((dish_id is null) = (item_name is not null) and (dish_id is null) = (item_cost is not null)),
	primary key (extra_id, position),
	foreign key (extra_id, organization_id) references extra (id, organization_id),
	foreign key (dish_id, organization_id) references dish (id, organization_id)
);

-- Which package, and which dish when nobody chose, serves a rate plan's meal plan.
create table meal_plan_package (
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	meal_plan text not null,
	extra_id uuid not null,
	dish_id uuid not null,
	primary key (property_id, meal_plan),
	foreign key (property_id, organization_id) references property (id, organization_id),
	foreign key (extra_id, organization_id) references extra (id, organization_id),
	foreign key (dish_id, organization_id) references dish (id, organization_id)
);

-- +goose StatementBegin
do $$
declare t text;
begin
	foreach t in array array['extra_scope', 'package_part', 'meal_plan_package'] loop
		execute format('alter table %I enable row level security', t);
		execute format('alter table %I force row level security', t);
		execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
			with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
		-- saving replaces these rows, which carry no money history
		execute format('grant select, insert, update, delete on %I to app', t);
	end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table meal_plan_package, package_part, extra_scope;
alter table extra drop constraint extra_price_check;
alter table extra add constraint extra_price_check check (price > 0) not valid;
alter table extra drop column category, drop column price_model, drop column meal_slot, drop column cutoff_hours,
	drop column notice_hours, drop column description, drop column photo, drop column photo_type,
	drop constraint extra_id_organization_id_key;

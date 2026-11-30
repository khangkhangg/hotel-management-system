-- +goose Up
-- What a booking included, copied when it was made, so later edits change nothing sold (room packages plan, task 9).
-- 1 row for each package part. Guests and dates are read from the room, so changes to the stay move the counts.
create table reservation_meal (
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	reservation_id uuid not null,
	reservation_room_id uuid not null,
	source text not null check (source in ('plan', 'offer')),
	item integer not null, -- the offer item, 0 for a meal plan
	offer_id uuid,
	extra_id uuid not null,
	position integer not null,
	dish_id uuid,
	item_name text,
	item_cost bigint,
	quantity integer not null check (quantity > 0),
	choice integer not null, -- above 0, parts with the same number are "pick 1 of"
	is_default boolean not null,
	slot text not null check (slot in ('breakfast', 'lunch', 'dinner')),
	day text not null check (day in ('every', 'arrival')),
	per_person boolean not null,
	ordered boolean not null, -- an occasion, whose dishes are meal_order rows and are not counted from here
	primary key (reservation_room_id, source, item, position),
	foreign key (property_id, organization_id) references property (id, organization_id),
	foreign key (reservation_id, organization_id) references reservation (id, organization_id),
	foreign key (reservation_room_id, organization_id) references reservation_room (id, organization_id),
	foreign key (offer_id, organization_id) references room_offer (id, organization_id),
	foreign key (extra_id, organization_id) references extra (id, organization_id),
	foreign key (dish_id, organization_id) references dish (id, organization_id)
);
create index reservation_meal_property_idx on reservation_meal (property_id, reservation_id);

-- A chosen dish that replaces an included default, so it is not charged.
alter table meal_order add column included boolean not null default false;

alter table reservation_meal enable row level security;
alter table reservation_meal force row level security;
create policy reservation_meal_isolation on reservation_meal using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
	with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update, delete on reservation_meal to app;

-- +goose Down
alter table meal_order drop column included;
drop table reservation_meal;

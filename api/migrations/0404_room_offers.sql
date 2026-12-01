-- +goose Up
-- A room offer is a room on a base rate plan sold together with packages (room packages plan, task 5).
create table room_offer (
	id uuid primary key,
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	name text not null check (btrim(name) <> ''),
	added_price bigint not null check (added_price between 1 and 1000000000),
	price_model text not null check (price_model in ('person_night', 'stay')),
	sale_from date,
	sale_to date,
	min_nights integer not null check (min_nights between 1 and 365),
	on_sale boolean not null,
	description text not null default '',
	photo bytea,
	photo_type text,
	created_at timestamptz not null,
	check (sale_to >= sale_from),
	unique (id, organization_id),
	unique (property_id, name),
	foreign key (property_id, organization_id) references property (id, organization_id)
);

-- A rate plan belongs to one room type, so an offer keeps one base plan for each room type it is sold on.
create table room_offer_plan (
	organization_id uuid not null references organization (id),
	offer_id uuid not null,
	room_type_id uuid not null,
	rate_plan_id uuid not null,
	primary key (offer_id, room_type_id),
	foreign key (offer_id, organization_id) references room_offer (id, organization_id),
	foreign key (room_type_id, organization_id) references room_type (id, organization_id),
	foreign key (rate_plan_id, organization_id) references rate_plan (id, organization_id)
);

create table room_offer_item (
	organization_id uuid not null references organization (id),
	offer_id uuid not null,
	position integer not null,
	extra_id uuid not null,
	day text not null check (day in ('arrival', 'every')),
	at_time time,
	primary key (offer_id, position),
	foreign key (offer_id, organization_id) references room_offer (id, organization_id),
	foreign key (extra_id, organization_id) references extra (id, organization_id)
);

-- +goose StatementBegin
do $$
declare t text;
begin
	foreach t in array array['room_offer', 'room_offer_plan', 'room_offer_item'] loop
		execute format('alter table %I enable row level security', t);
		execute format('alter table %I force row level security', t);
		execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
			with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
		-- saving an offer replaces its plans and items, which carry no money history
		execute format('grant select, insert, update, delete on %I to app', t);
	end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table room_offer_item, room_offer_plan, room_offer;

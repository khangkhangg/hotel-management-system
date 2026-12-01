-- +goose Up
-- The tax rate a meal was sold at, copied from its package. Null is the hotel's rate, as on every other line.
alter table folio_line add column vat_percent integer check (vat_percent between 0 and 100);

-- One dish, for one stay, on one date and meal time (room packages plan, task 6).
create table meal_order (
	id uuid primary key,
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	reservation_id uuid not null,
	extra_id uuid not null,
	dish_id uuid, -- null for a package that holds items only, such as a cake
	date date not null,
	slot text not null check (slot in ('breakfast', 'lunch', 'dinner')),
	portions integer not null check (portions between 1 and 100000),
	source text not null check (source in ('staff', 'guest', 'offer')),
	status text not null default 'ordered' check (status in ('ordered', 'served', 'cancelled', 'waiting')),
	-- the bill lines of this date's sale, 1 for each tax rate; empty when the meal is not charged on its own
	folio_line_ids uuid[] not null default '{}',
	entered_by uuid references app_user (id),
	late_reason text not null default '',
	idempotency_key text not null default '',
	created_at timestamptz not null,
	foreign key (property_id, organization_id) references property (id, organization_id),
	foreign key (reservation_id, organization_id) references reservation (id, organization_id),
	foreign key (extra_id, organization_id) references extra (id, organization_id),
	foreign key (dish_id, organization_id) references dish (id, organization_id)
);
create index meal_order_stay_idx on meal_order (reservation_id, date);

alter table meal_order enable row level security;
alter table meal_order force row level security;
create policy meal_order_isolation on meal_order using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
	with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
-- orders carry money, so they are cancelled and never deleted
grant select, insert, update on meal_order to app;

-- +goose Down
drop table meal_order;
alter table folio_line drop column vat_percent;

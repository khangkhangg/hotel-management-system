-- +goose Up
-- What was paid at the market (room packages plan, task 15). Money is in the smallest unit and
-- quantities are thousandths of the unit. Rows are never changed or deleted, except for the receipt.
create table purchase (
	id uuid primary key,
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	paid_on date not null, -- the hotel's date, which decides the budget month
	buyer text not null, -- picked from the kitchen names, not verified
	reason text not null default '',
	total bigint not null check (total >= 0),
	photo bytea,
	photo_type text,
	idempotency_key text not null check (idempotency_key <> ''),
	recorded_by uuid references app_user (id),
	created_at timestamptz not null,
	unique (property_id, idempotency_key),
	unique (id, organization_id),
	foreign key (property_id, organization_id) references property (id, organization_id)
);

create table purchase_line (
	organization_id uuid not null references organization (id),
	purchase_id uuid not null,
	position integer not null,
	ingredient_id uuid, -- null for a package item such as flowers
	name text not null,
	unit text not null,
	expected_quantity bigint not null check (expected_quantity >= 0),
	expected bigint, -- null while there was no price
	quantity bigint not null check (quantity > 0),
	paid bigint not null check (paid >= 0),
	price_used boolean not null default false,
	unit_cost_before bigint, -- the ingredient's price that "Use this price" replaced
	primary key (purchase_id, position),
	foreign key (purchase_id, organization_id) references purchase (id, organization_id),
	foreign key (ingredient_id, organization_id) references ingredient (id, organization_id)
);

-- +goose StatementBegin
do $$
declare t text;
begin
	foreach t in array array['purchase', 'purchase_line'] loop
		execute format('alter table %I enable row level security', t);
		execute format('alter table %I force row level security', t);
		execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
			with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
		execute format('grant select, insert on %I to app', t);
	end loop;
end $$;
-- +goose StatementEnd
grant update (photo, photo_type) on purchase to app;

-- +goose Down
drop table purchase_line, purchase;

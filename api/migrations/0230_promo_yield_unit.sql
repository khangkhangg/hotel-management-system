-- +goose Up
-- Promo codes: who may use one, when it starts and ends, a monthly cap, and what a use did.
alter table promo_code
	add column audience text not null default 'anyone' check (audience in ('anyone', 'past_guests', 'seller')),
	add column channel_id uuid references sales_channel (id) on delete set null,
	add column weekdays integer not null default 0 check (weekdays between 0 and 127),
	add column starts_on date,
	add column expires_on date,
	add column monthly_cap integer check (monthly_cap is null or monthly_cap >= 1),
	add column return_on_cancel boolean not null default true;

create table promo_use (
	id uuid primary key,
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	promo_code_id uuid references promo_code (id) on delete set null,
	code text not null,
	reservation_id uuid not null,
	discount bigint not null check (discount >= 0),
	source text not null default '',
	used_at timestamptz not null,
	returned_at timestamptz,
	foreign key (property_id, organization_id) references property (id, organization_id),
	foreign key (reservation_id, organization_id) references reservation (id, organization_id)
);
create index promo_use_code_idx on promo_use (promo_code_id, used_at);
create index promo_use_reservation_idx on promo_use (reservation_id);

alter table promo_use enable row level security;
alter table promo_use force row level security;
create policy promo_use_isolation on promo_use using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
	with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update, delete on promo_use to app;

alter table reservation add column promo_code text not null default '';

-- Past guests who agreed to offers (the guest list for a code).
alter table guest add column accepts_offers boolean not null default false;

-- Yield rules: a minimum stay kind and the days of the week a rule covers (0 means every day).
alter table yield_rule drop constraint yield_rule_kind_check;
alter table yield_rule add constraint yield_rule_kind_check check (kind in ('auto_close', 'sell_limit', 'availability_cap', 'rate_adjust', 'min_stay'));
alter table yield_rule add column weekdays integer not null default 0 check (weekdays between 0 and 127);

-- +goose Down
alter table yield_rule drop column weekdays;
delete from yield_rule where kind = 'min_stay';
alter table yield_rule drop constraint yield_rule_kind_check;
alter table yield_rule add constraint yield_rule_kind_check check (kind in ('auto_close', 'sell_limit', 'availability_cap', 'rate_adjust'));
alter table guest drop column accepts_offers;
alter table reservation drop column promo_code;
drop table promo_use;
alter table promo_code drop column return_on_cancel, drop column monthly_cap, drop column expires_on, drop column starts_on,
	drop column weekdays, drop column channel_id, drop column audience;

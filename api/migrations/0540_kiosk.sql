-- +goose Up
-- Self check-in on a paired tablet in the lobby. The tablet has a device key and no staff session.
create table kiosk_settings (
	property_id uuid primary key,
	organization_id uuid not null references organization (id),
	enabled boolean not null default false,
	rules text not null default '' check (char_length(rules) <= 4000),
	key_text text not null default '' check (char_length(key_text) <= 500),
	wifi_name text not null default '' check (char_length(wifi_name) <= 200),
	wifi_password text not null default '' check (char_length(wifi_password) <= 200),
	breakfast text not null default '' check (char_length(breakfast) <= 500),
	foreign key (property_id, organization_id) references property (id, organization_id)
);

create table kiosk_pairing (
	id uuid primary key,
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	code_hash text not null,
	name text not null check (btrim(name) <> '' and char_length(name) <= 100),
	expires_at timestamptz not null,
	used_at timestamptz,
	foreign key (property_id, organization_id) references property (id, organization_id)
);
create index kiosk_pairing_code_idx on kiosk_pairing (property_id, code_hash);

create table kiosk_device (
	id uuid primary key,
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	name text not null,
	key_hash text not null,
	last_seen_at timestamptz not null,
	revoked_at timestamptz,
	created_at timestamptz not null,
	foreign key (property_id, organization_id) references property (id, organization_id),
	unique (id, organization_id)
);
create index kiosk_device_key_idx on kiosk_device (property_id, key_hash);

create table kiosk_visit (
	id uuid primary key,
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	device_id uuid not null,
	reservation_id uuid,
	token_hash text not null,
	state text not null default 'filling' check (state in ('filling', 'waiting', 'help', 'closed')),
	expires_at timestamptz not null,
	created_at timestamptz not null,
	foreign key (property_id, organization_id) references property (id, organization_id),
	foreign key (device_id, organization_id) references kiosk_device (id, organization_id),
	foreign key (reservation_id, organization_id) references reservation (id, organization_id)
);
create index kiosk_visit_token_idx on kiosk_visit (token_hash);
create index kiosk_visit_property_idx on kiosk_visit (property_id, state);

create table stay_signature (
	reservation_id uuid primary key,
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	signature bytea not null check (octet_length(signature) between 1 and 204800),
	rules text not null,
	locale text not null,
	signed_at timestamptz not null,
	foreign key (property_id, organization_id) references property (id, organization_id),
	foreign key (reservation_id, organization_id) references reservation (id, organization_id)
);

-- +goose StatementBegin
do $$
declare t text;
begin
	foreach t in array array['kiosk_settings', 'kiosk_pairing', 'kiosk_device', 'kiosk_visit', 'stay_signature'] loop
		execute format('alter table %I enable row level security', t);
		execute format('alter table %I force row level security', t);
		execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
			with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
		execute format('grant select, insert, update, delete on %I to app', t);
	end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table stay_signature;
drop table kiosk_visit;
drop table kiosk_device;
drop table kiosk_pairing;
drop table kiosk_settings;

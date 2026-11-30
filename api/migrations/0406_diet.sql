-- +goose Up
-- What each person of a stay cannot eat (room packages plan, task 7). Health data, so it is erased with the guest.
create table reservation_diet (
	organization_id uuid not null references organization (id),
	reservation_id uuid not null,
	person integer not null check (person between 1 and 100),
	status text not null check (status in ('not_asked', 'none', 'allergens')),
	allergens text[] not null default '{}',
	confirmed_by uuid references app_user (id),
	confirmed_at timestamptz not null,
	check ((status = 'allergens') = (cardinality(allergens) > 0)),
	primary key (reservation_id, person),
	foreign key (reservation_id, organization_id) references reservation (id, organization_id)
);

alter table reservation_diet enable row level security;
alter table reservation_diet force row level security;
create policy reservation_diet_isolation on reservation_diet using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
	with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update, delete on reservation_diet to app;

-- +goose Down
drop table reservation_diet;

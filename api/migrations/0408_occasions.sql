-- +goose Up
-- Who sets an occasion up and what they should know, typed once on the package (room packages plan, task 10).
alter table extra
	add column staff_owner uuid references app_user (id),
	add column setup_note text not null default '';

-- 1 occasion of a stay on a date. The setup details are copied from the package when it is ordered.
create table meal_occasion (
	organization_id uuid not null references organization (id),
	property_id uuid not null,
	reservation_id uuid not null,
	extra_id uuid not null,
	date date not null,
	at_time time not null,
	staff_owner uuid references app_user (id),
	setup_note text not null default '',
	reminded_at timestamptz,
	done_at timestamptz,
	done_by uuid references app_user (id),
	primary key (reservation_id, extra_id, date),
	foreign key (property_id, organization_id) references property (id, organization_id),
	foreign key (reservation_id, organization_id) references reservation (id, organization_id),
	foreign key (extra_id, organization_id) references extra (id, organization_id)
);
create index meal_occasion_day_idx on meal_occasion (property_id, date);

alter table meal_occasion enable row level security;
alter table meal_occasion force row level security;
create policy meal_occasion_isolation on meal_occasion using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
	with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update on meal_occasion to app;

-- +goose Down
drop table meal_occasion;
alter table extra drop column staff_owner, drop column setup_note;

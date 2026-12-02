-- +goose Up
-- The public demo hotel is one organization of its own, so visitors never share rows with a real hotel.
alter table organization add column is_demo boolean not null default false;
create unique index organization_one_demo on organization ((true)) where is_demo;

-- Anyone may see that the demo organization exists (its name), which is how sign-in finds it before an organization is chosen.
create policy organization_demo_visible on organization for select using (is_demo);

-- +goose StatementBegin
create function demo_org_id() returns uuid language sql stable as $$
	select id from organization where is_demo
$$;
-- +goose StatementEnd
grant execute on function demo_org_id() to app;

-- +goose Down
drop function demo_org_id();
drop policy organization_demo_visible on organization;
drop index organization_one_demo;
alter table organization drop column is_demo;

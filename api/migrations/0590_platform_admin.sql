-- +goose Up
-- Platform administration: the people who run the service, not a hotel. They are named in the
-- server's settings, never in this database. Their reach is these few policies and the
-- app.platform_admin setting that only the platform package sets, inside one transaction.
alter table organization add column plan text not null default 'standard' check (btrim(plan) <> '');
alter table organization add column active boolean not null default true;

-- +goose StatementBegin
create function platform_admin_active() returns boolean language sql stable as
$$ select coalesce(current_setting('app.platform_admin', true), '') = 'on' $$;
-- +goose StatementEnd

create policy organization_platform on organization for all
  using (platform_admin_active()) with check (platform_admin_active());
create policy property_platform on property for select using (platform_admin_active());
create policy membership_platform on membership for all
  using (platform_admin_active()) with check (platform_admin_active());

-- Work a platform admin asks for that belongs to no organization, such as a demo reseed.
create table platform_request (
  id uuid primary key,
  kind text not null check (kind in ('demo_reseed')),
  requested_by uuid not null references app_user (id),
  requested_at timestamptz not null default now()
);
grant select, insert on platform_request to app;
grant select on goose_db_version to app;

-- +goose Down
drop table platform_request;
drop policy membership_platform on membership;
drop policy property_platform on property;
drop policy organization_platform on organization;
drop function platform_admin_active();
alter table organization drop column active;
alter table organization drop column plan;

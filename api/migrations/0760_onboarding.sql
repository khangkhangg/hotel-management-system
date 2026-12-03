-- +goose Up
-- Where a new owner stopped in the first-run wizard. A property with no row never used the wizard (older hotels).
create table onboarding_progress (
  property_id uuid primary key,
  organization_id uuid not null references organization (id),
  step text not null default 'basics',
  skipped text[] not null default '{}',
  done boolean not null default false,
  updated_at timestamptz not null,
  foreign key (property_id, organization_id) references property (id, organization_id)
);

alter table onboarding_progress enable row level security;
alter table onboarding_progress force row level security;
create policy onboarding_progress_isolation on onboarding_progress
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update on onboarding_progress to app;

-- +goose Down
drop table onboarding_progress;

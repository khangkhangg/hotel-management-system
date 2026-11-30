-- +goose Up
-- A manager asks the owner to change the hotel rules; the owner marks the ask done or declined.
create table rule_request (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  requested_by uuid not null references app_user (id),
  note text not null check (btrim(note) <> '' and char_length(note) <= 500),
  status text not null default 'open' check (status in ('open', 'done', 'declined')),
  created_at timestamptz not null default now(),
  answered_at timestamptz,
  foreign key (property_id, organization_id) references property (id, organization_id) on delete cascade
);
create index rule_request_property on rule_request (property_id, created_at desc);
alter table rule_request enable row level security;
alter table rule_request force row level security;
create policy rule_request_isolation on rule_request
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update on rule_request to app;

-- +goose Down
drop table rule_request;

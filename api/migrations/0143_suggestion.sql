-- +goose Up
-- One record for every suggestion an engine makes (price, promo, reply, extra). A person
-- approves or rejects it; the engine that made it applies the change.
create table suggestion (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  kind text not null check (kind in ('price', 'promo', 'reply', 'extra')),
  target text not null default '',
  title text not null,
  change jsonb not null default '{}',
  reason jsonb not null default '[]', -- list of {label, value, note}
  expected_effect bigint not null default 0, -- minor units of the property currency
  risk text not null check (risk in ('safe', 'check')),
  confidence text not null check (confidence in ('high', 'medium', 'low')),
  state text not null default 'open' check (state in ('open', 'approved', 'rejected', 'expired', 'undone')),
  expires_at timestamptz not null,
  decided_by uuid references app_user (id),
  decided_at timestamptz,
  created_at timestamptz not null default now(),
  foreign key (property_id, organization_id) references property (id, organization_id)
);
create index suggestion_open on suggestion (property_id, state, expires_at);

-- +goose StatementBegin
do $$ begin
  alter table suggestion enable row level security;
  alter table suggestion force row level security;
  create policy suggestion_isolation on suggestion
    using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
    with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
  grant select, insert, update on suggestion to app;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table suggestion;

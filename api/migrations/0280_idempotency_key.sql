-- +goose Up
-- One row per queued action a phone sent: the first send runs, a repeat gets the same answer.
create table idempotency_key (
  organization_id uuid not null references organization (id),
  user_id uuid not null,
  key text not null,
  method text not null,
  path text not null,
  status integer not null default 0, -- 0 while the first send is still running
  content_type text not null default '',
  body bytea not null default ''::bytea,
  created_at timestamptz not null default now(),
  primary key (organization_id, user_id, key)
);

-- +goose StatementBegin
do $$ begin
  alter table idempotency_key enable row level security;
  alter table idempotency_key force row level security;
  execute $p$create policy idempotency_key_isolation on idempotency_key
    using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
    with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$;
  grant select, insert, update, delete on idempotency_key to app;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table idempotency_key;

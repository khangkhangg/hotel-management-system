-- +goose Up
-- Which e-invoice provider a property uses, and how it is set up. Plain settings sit in settings;
-- every secret is sealed (AES-GCM) in secrets and is never sent back to the browser.
create table invoice_provider (
  property_id uuid primary key,
  organization_id uuid not null references organization (id),
  provider text not null,
  settings jsonb not null default '{}',
  secrets bytea not null default '',
  tested_at timestamptz,
  tested_ok boolean not null default false,
  tested_message text not null default '',
  updated_by uuid references app_user (id),
  updated_at timestamptz not null,
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- +goose StatementBegin
do $$
begin
  alter table invoice_provider enable row level security;
  alter table invoice_provider force row level security;
  create policy invoice_provider_isolation on invoice_provider using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
    with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
  grant select, insert, update on invoice_provider to app;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table invoice_provider;

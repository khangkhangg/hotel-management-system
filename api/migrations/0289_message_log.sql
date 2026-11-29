-- +goose Up
-- One row for every automatic message tried. The Sent tab reads it.
create table message_log (
  id uuid primary key,
  organization_id uuid not null references organization(id),
  property_id uuid not null,
  reservation_id uuid,
  guest_name text not null default '',
  kind text not null,
  channel text not null check (channel in ('email', 'whatsapp', 'chat')),
  status text not null check (status in ('sent', 'bounced', 'no_email')),
  sent_at timestamptz not null,
  foreign key (property_id, organization_id) references property (id, organization_id)
);
create index message_log_recent on message_log (property_id, sent_at desc);

alter table message_log enable row level security;
alter table message_log force row level security;
create policy message_log_isolation on message_log using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert on message_log to app;

-- +goose Down
drop table message_log;

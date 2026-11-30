-- +goose Up
-- One small photo per problem report, kept with the ticket. The type is sniffed by the server, never taken from the client.
create table ticket_photo (
  ticket_id uuid primary key,
  organization_id uuid not null references organization (id),
  content_type text not null check (content_type in ('image/png', 'image/jpeg', 'image/webp')),
  data bytea not null check (octet_length(data) <= 2097152),
  created_at timestamptz not null,
  foreign key (ticket_id, organization_id) references maintenance_ticket (id, organization_id)
);

-- +goose StatementBegin
do $$
begin
  alter table ticket_photo enable row level security;
  alter table ticket_photo force row level security;
  create policy ticket_photo_isolation on ticket_photo using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
    with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
  grant select, insert, update on ticket_photo to app;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table ticket_photo;

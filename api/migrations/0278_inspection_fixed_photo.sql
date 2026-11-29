-- +goose Up
-- Problems the inspector fixed on the spot stay on the record. Sending a room back adds minutes to its cleaning.
alter table room_inspection add column fixed text[] not null default '{}';
alter table room_inspection add unique (id, organization_id);
alter table housekeeping_task add column extra_minutes integer not null default 0 check (extra_minutes >= 0);

-- One small photo per inspection. The type is sniffed by the server, never taken from the client.
create table inspection_photo (
  inspection_id uuid primary key,
  organization_id uuid not null references organization (id),
  content_type text not null check (content_type in ('image/png', 'image/jpeg', 'image/webp')),
  data bytea not null check (octet_length(data) <= 2097152),
  created_at timestamptz not null,
  foreign key (inspection_id, organization_id) references room_inspection (id, organization_id)
);

-- +goose StatementBegin
do $$ begin
  alter table inspection_photo enable row level security;
  alter table inspection_photo force row level security;
  create policy inspection_photo_isolation on inspection_photo using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
    with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
  grant select, insert, update on inspection_photo to app;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table inspection_photo;
alter table housekeeping_task drop column extra_minutes;
alter table room_inspection drop constraint room_inspection_id_organization_id_key;
alter table room_inspection drop column fixed;

-- +goose Up
-- A group booking can hold its rooms: the unused rooms are taken off sale night by night (inventory.blocked) until the
-- stays are linked, the group is released, or the release date comes.
alter table group_booking add column room_type_id uuid;
alter table group_booking add foreign key (room_type_id, organization_id) references room_type (id, organization_id);

create table group_hold_night (
  group_id uuid not null,
  organization_id uuid not null references organization (id),
  room_type_id uuid not null,
  date date not null,
  rooms int not null check (rooms >= 0),
  primary key (group_id, date),
  foreign key (group_id, organization_id) references group_booking (id, organization_id),
  foreign key (room_type_id, organization_id) references room_type (id, organization_id)
);

-- +goose StatementBegin
do $$
begin
  alter table group_hold_night enable row level security;
  alter table group_hold_night force row level security;
  create policy group_hold_night_isolation on group_hold_night
    using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
    with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
end $$;
-- +goose StatementEnd

grant select, insert, update, delete on group_hold_night to app;

-- +goose Down
drop table group_hold_night;
alter table group_booking drop column room_type_id;

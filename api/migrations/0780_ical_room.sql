-- +goose Up
-- A calendar link can belong to one room, so a room type with three rooms gives three links. A room link shows only the nights its own room is taken.
alter table ical_feed add column room_id uuid, add foreign key (room_id, organization_id) references room (id, organization_id) on delete cascade;
alter table ical_feed drop constraint ical_feed_pkey;
create unique index ical_feed_type_idx on ical_feed (room_type_id) where room_id is null;
create unique index ical_feed_room_idx on ical_feed (room_id) where room_id is not null;

-- An imported calendar can say which room it belongs to. Its nights still close one unit of the room type.
alter table ical_import add column room_id uuid, add foreign key (room_id, organization_id) references room (id, organization_id) on delete set null (room_id);

drop function ical_feed_lookup(text);
-- +goose StatementBegin
create function ical_feed_lookup(p_token text) returns table (organization_id uuid, property_id uuid, room_type_id uuid, room_id uuid)
language sql stable security definer set search_path = public, pg_temp as $$
select f.organization_id, f.property_id, f.room_type_id, f.room_id from ical_feed f where f.token = p_token
$$;
-- +goose StatementEnd
revoke all on function ical_feed_lookup(text) from public;
grant execute on function ical_feed_lookup(text) to app;

-- +goose Down
drop function ical_feed_lookup(text);
-- +goose StatementBegin
create function ical_feed_lookup(p_token text) returns table (organization_id uuid, property_id uuid, room_type_id uuid)
language sql stable security definer set search_path = public, pg_temp as $$
select f.organization_id, f.property_id, f.room_type_id from ical_feed f where f.token = p_token
$$;
-- +goose StatementEnd
revoke all on function ical_feed_lookup(text) from public;
grant execute on function ical_feed_lookup(text) to app;
alter table ical_import drop column room_id;
delete from ical_feed where room_id is not null;
drop index ical_feed_room_idx;
drop index ical_feed_type_idx;
alter table ical_feed drop column room_id, add primary key (room_type_id);

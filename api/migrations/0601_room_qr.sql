-- +goose Up
-- One short code per room, printed as a QR in the room. The code opens the stay page, and the guest still proves the booking there.
create table room_qr (
  room_id uuid primary key references room (id) on delete cascade,
  organization_id uuid not null references organization(id),
  property_id uuid not null,
  code text not null unique check (code ~ '^[a-z2-9]{10}$'),
  foreign key (property_id, organization_id) references property (id, organization_id)
);
alter table room_qr enable row level security;
create policy room_qr_isolation on room_qr
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert on room_qr to app;

-- A guest has no session, so the printed code is turned into a room here.
-- +goose StatementBegin
create function room_by_qr(p_code text) returns table (organization_id uuid, property_id uuid, room_id uuid)
language sql stable security definer set search_path = public, pg_temp as $$
  select organization_id, property_id, room_id from room_qr where code = p_code
$$;
-- +goose StatementEnd
revoke all on function room_by_qr(text) from public;
grant execute on function room_by_qr(text) to app;

-- +goose Down
drop function room_by_qr(text);
drop table room_qr;

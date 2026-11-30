-- +goose Up
-- The local temporary residence declaration of a foreign guest: one record per stay, saved by the desk or by the guest online.
-- The room and the dates are copied from the stay when the record is saved, so the export reads one table.
create table stay_registration (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  reservation_id uuid not null,
  full_name text not null check (btrim(full_name) <> '' and char_length(full_name) <= 200),
  date_of_birth date not null,
  sex text not null check (sex in ('female', 'male', 'other')),
  nationality text not null check (btrim(nationality) <> '' and char_length(nationality) <= 100),
  document_type text not null check (document_type in ('passport', 'id_card', 'other')),
  document_number text not null check (btrim(document_number) <> '' and char_length(document_number) <= 100),
  document_expiry date,
  visa_type text not null default '' check (char_length(visa_type) <= 100),
  visa_expiry date,
  entry_date date,
  port_of_entry text not null default '' check (char_length(port_of_entry) <= 200),
  purpose_of_stay text not null default '' check (char_length(purpose_of_stay) <= 200),
  room text not null default '',
  arrival_date date not null,
  departure_date date not null,
  arrival_time text not null default '',
  requests text not null default '' check (char_length(requests) <= 1000),
  signed_name text not null default '' check (char_length(signed_name) <= 200),
  document_photo bytea check (octet_length(document_photo) <= 2097152),
  document_photo_type text not null default '' check (document_photo_type in ('', 'image/png', 'image/jpeg')),
  status text not null default 'received' check (status in ('received', 'verified')),
  created_by uuid references app_user (id),
  created_at timestamptz not null,
  updated_at timestamptz not null,
  foreign key (property_id, organization_id) references property (id, organization_id),
  foreign key (reservation_id, organization_id) references reservation (id, organization_id),
  unique (property_id, reservation_id)
);

create index stay_registration_arrival_idx on stay_registration (property_id, arrival_date);

alter table stay_registration enable row level security;
alter table stay_registration force row level security;
create policy stay_registration_isolation on stay_registration
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update on stay_registration to app;

-- +goose Down
drop table stay_registration;

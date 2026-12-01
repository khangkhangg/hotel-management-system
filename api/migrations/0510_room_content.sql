-- +goose Up
-- Photos and descriptions of room types, and smaller copies of every photo.
alter table room_type add constraint room_type_of_property unique (id, property_id, organization_id);

alter table property_photo
  add column room_type_id uuid,
  add column width int not null default 0 check (width >= 0),
  add column height int not null default 0 check (height >= 0),
  add constraint property_photo_room_type foreign key (room_type_id, property_id, organization_id) references room_type (id, property_id, organization_id) on delete cascade,
  drop constraint property_photo_kind_check,
  add constraint property_photo_kind_check check (kind in ('gallery', 'logo', 'room')),
  add constraint property_photo_room_check check ((kind = 'room') = (room_type_id is not null)),
  add constraint property_photo_of_org unique (id, organization_id);

-- one hotel cover and one first photo per room type
drop index property_photo_one_cover;
create unique index property_photo_one_cover on property_photo (property_id, coalesce(room_type_id, property_id)) where cover;

create table property_photo_size (
  photo_id uuid not null,
  organization_id uuid not null references organization (id),
  width int not null check (width in (400, 800, 1600)),
  content_type text not null check (content_type = 'image/jpeg'),
  data bytea not null,
  primary key (photo_id, width),
  foreign key (photo_id, organization_id) references property_photo (id, organization_id) on delete cascade
);

create table room_type_text (
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  room_type_id uuid not null,
  locale text not null check (locale in ('en', 'zh-Hans', 'hi', 'es', 'fr', 'ar', 'bn', 'pt', 'ru', 'ur')),
  body text not null check (btrim(body) <> '' and char_length(body) <= 300),
  auto boolean not null default false,
  primary key (room_type_id, locale),
  foreign key (room_type_id, property_id, organization_id) references room_type (id, property_id, organization_id) on delete cascade
);

alter table property_photo_size enable row level security;
alter table property_photo_size force row level security;
create policy property_photo_size_isolation on property_photo_size using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
alter table room_type_text enable row level security;
alter table room_type_text force row level security;
create policy room_type_text_isolation on room_type_text using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);

grant select, insert, update, delete on property_photo_size, room_type_text to app;

-- +goose Down
drop table room_type_text;
drop table property_photo_size;
-- forced row level security would hide every row from the owner's delete
alter table property_photo no force row level security;
delete from property_photo where kind = 'room';
alter table property_photo force row level security;
drop index property_photo_one_cover;
alter table property_photo
  drop constraint property_photo_of_org,
  drop constraint property_photo_room_check,
  drop constraint property_photo_kind_check,
  add constraint property_photo_kind_check check (kind in ('gallery', 'logo')),
  drop constraint property_photo_room_type,
  drop column room_type_id, drop column width, drop column height;
create unique index property_photo_one_cover on property_photo (property_id) where cover;
alter table room_type drop constraint room_type_of_property;

-- +goose Up
-- What a guest reads about a room type before choosing it. Empty until the hotel fills it in.
alter table room_type
  add column size_m2 int not null default 0 check (size_m2 >= 0),
  add column beds text not null default '',
  add column amenities text[] not null default '{}';

-- +goose Down
alter table room_type drop column amenities, drop column beds, drop column size_m2;

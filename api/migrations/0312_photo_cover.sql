-- +goose Up
-- One gallery photo is the cover: the guest page shows it first.
alter table property_photo add column cover boolean not null default false;
create unique index property_photo_one_cover on property_photo (property_id) where cover;

-- +goose Down
drop index property_photo_one_cover;
alter table property_photo drop column cover;

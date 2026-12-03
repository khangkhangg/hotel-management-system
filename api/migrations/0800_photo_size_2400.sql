-- +goose Up
-- A copy 2400 px wide serves the full-width strips on large screens. Stored originals and the 400, 800 and 1600 copies stay as they are.
alter table property_photo_size drop constraint property_photo_size_width_check;
alter table property_photo_size add constraint property_photo_size_width_check check (width in (400, 800, 1600, 2400));

-- +goose Down
delete from property_photo_size where width = 2400;
alter table property_photo_size drop constraint property_photo_size_width_check;
alter table property_photo_size add constraint property_photo_size_width_check check (width in (400, 800, 1600));

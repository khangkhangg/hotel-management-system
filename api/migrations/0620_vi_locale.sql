-- +goose Up
-- Vietnamese joins the guest site languages.
alter table property_text drop constraint property_text_locale_check;
alter table property_text add constraint property_text_locale_check check (locale in ('en', 'vi', 'zh-Hans', 'hi', 'es', 'fr', 'ar', 'bn', 'pt', 'ru', 'ur'));
alter table room_type_text drop constraint room_type_text_locale_check;
alter table room_type_text add constraint room_type_text_locale_check check (locale in ('en', 'vi', 'zh-Hans', 'hi', 'es', 'fr', 'ar', 'bn', 'pt', 'ru', 'ur'));

-- +goose Down
alter table property_text drop constraint property_text_locale_check;
alter table property_text add constraint property_text_locale_check check (locale in ('en', 'zh-Hans', 'hi', 'es', 'fr', 'ar', 'bn', 'pt', 'ru', 'ur'));
alter table room_type_text drop constraint room_type_text_locale_check;
alter table room_type_text add constraint room_type_text_locale_check check (locale in ('en', 'zh-Hans', 'hi', 'es', 'fr', 'ar', 'bn', 'pt', 'ru', 'ur'));

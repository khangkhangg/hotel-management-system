-- +goose Up
-- The staff language belongs to the account, so it follows the person to any browser. Empty means "not chosen yet".
alter table app_user add column locale text check (locale in ('en', 'vi', 'zh-Hans', 'hi', 'es', 'fr', 'ar', 'bn', 'pt', 'ru', 'ur'));

-- +goose Down
alter table app_user drop column locale;

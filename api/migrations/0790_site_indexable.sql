-- +goose Up
-- Whether search engines may index the public booking page. Off until the owner says so.
alter table property_brand add column site_indexable boolean not null default false;

-- +goose Down
alter table property_brand drop column site_indexable;

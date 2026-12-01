-- +goose Up
alter table property_brand
  add column theme text not null default 'classic'
    check (theme in ('classic','elegant','modern','retreat','simple','busy','tech')),
  alter column color set default '#1F5F4F';

-- +goose Down
alter table property_brand drop column theme, alter column color drop default;

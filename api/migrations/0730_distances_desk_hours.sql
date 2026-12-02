-- +goose Up
-- How far the hotel is from places guests ask about (label, amount, km or min) and when the front desk is open. Empty means not shown.
alter table property
  add column distances jsonb not null default '[]' check (jsonb_typeof(distances) = 'array'),
  add column desk_hours text not null default '' check (char_length(desk_hours) <= 60);

-- +goose Down
alter table property drop column desk_hours, drop column distances;

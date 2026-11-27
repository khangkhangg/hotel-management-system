-- +goose Up
-- Where a guest came from when they booked on the hotel's own page. Empty means not known.
alter table reservation
  add column utm_source text not null default '',
  add column utm_medium text not null default '',
  add column utm_campaign text not null default '',
  add column referrer_host text not null default '';

-- +goose Down
alter table reservation drop column utm_source, drop column utm_medium, drop column utm_campaign, drop column referrer_host;

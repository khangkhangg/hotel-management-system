-- +goose Up
-- A service is an extra the guest asks for instead of buying at once (needs_approval): the desk answers, and the price reaches the bill on accept.
-- Its description, photo, notice_hours (lead time) and daily_limit are the columns packages already use.
alter table extra
  add column needs_slot boolean not null default false,
  add column open_from time,
  add column open_to time,
  add constraint extra_hours_check check (open_from is null or open_to is null or open_to > open_from);

-- +goose Down
alter table extra drop constraint extra_hours_check;
alter table extra drop column open_to, drop column open_from, drop column needs_slot;

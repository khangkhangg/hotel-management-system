-- +goose Up
-- A valuable is kept 90 days, anything else 30. An item given to the police or commune keeps their record number.
alter table lost_item
  add column valuable boolean not null default false,
  add column keep_until date,
  add column police_record text not null default '' check (char_length(police_record) <= 100);
update lost_item set keep_until = found_on + 30;
alter table lost_item alter column keep_until set not null;
alter table lost_item drop constraint lost_item_status_check;
alter table lost_item add constraint lost_item_status_check check (status in ('stored', 'returned', 'discarded', 'handed'));

-- +goose Down
alter table lost_item drop constraint lost_item_status_check;
update lost_item set status = 'discarded' where status = 'handed';
alter table lost_item add constraint lost_item_status_check check (status in ('stored', 'returned', 'discarded'));
alter table lost_item drop column valuable, drop column keep_until, drop column police_record;

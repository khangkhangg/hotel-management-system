-- +goose Up
-- Six automatic messages share the switch table with the three automatic actions. Days is the timing and channel is where it goes.
alter table automation_setting drop constraint automation_setting_kind_check;
alter table automation_setting add constraint automation_setting_kind_check check (kind in
  ('no_show', 'room_ready', 'review_request', 'booking_confirmation', 'checkin_invite', 'reconfirm', 'waiting_list'));
alter table automation_setting
  add column days int not null default 0 check (days between 0 and 30),
  add column channel text not null default 'email' check (channel in ('email', 'whatsapp'));

-- +goose Down
alter table automation_setting drop column channel, drop column days;
delete from automation_setting where kind in ('booking_confirmation', 'checkin_invite', 'reconfirm', 'waiting_list');
alter table automation_setting drop constraint automation_setting_kind_check;
alter table automation_setting add constraint automation_setting_kind_check check (kind in ('no_show', 'room_ready', 'review_request'));

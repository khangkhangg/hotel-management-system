-- +goose Up
-- Door code and wifi for a guest who has arrived. The door PIN is sealed; the guest sees it on the booking page only.
alter table kiosk_settings
  add column release_rule text not null default 'after_checkin'
  check (release_rule in ('after_checkin', 'arrival_day_after_id', 'after_payment'));

create table room_access (
  room_id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  door_pin_sealed bytea,
  wifi_name text not null default '' check (char_length(wifi_name) <= 200),
  wifi_password text not null default '' check (char_length(wifi_password) <= 200),
  note text not null default '' check (char_length(note) <= 500),
  updated_at timestamptz not null,
  foreign key (room_id, organization_id) references room (id, organization_id),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

alter table room_access enable row level security;
alter table room_access force row level security;
create policy room_access_isolation on room_access
  using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
  with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update, delete on room_access to app;

alter table message_template drop constraint message_template_rule_kind_check;
alter table message_template add constraint message_template_rule_kind_check
  check (rule_kind in ('booking_confirmation', 'checkin_invite', 'reconfirm', 'room_ready', 'review_request', 'waiting_list', 'arrival_info'));

alter table automation_setting drop constraint automation_setting_kind_check;
alter table automation_setting add constraint automation_setting_kind_check
  check (kind in ('no_show', 'room_ready', 'review_request', 'booking_confirmation', 'checkin_invite', 'reconfirm', 'waiting_list', 'arrival_info'));

-- +goose Down
delete from automation_setting where kind = 'arrival_info';
alter table automation_setting drop constraint automation_setting_kind_check;
alter table automation_setting add constraint automation_setting_kind_check
  check (kind in ('no_show', 'room_ready', 'review_request', 'booking_confirmation', 'checkin_invite', 'reconfirm', 'waiting_list'));
alter table message_template drop constraint message_template_rule_kind_check;
alter table message_template add constraint message_template_rule_kind_check
  check (rule_kind in ('booking_confirmation', 'checkin_invite', 'reconfirm', 'room_ready', 'review_request', 'waiting_list'));
drop table room_access;
alter table kiosk_settings drop column release_rule;

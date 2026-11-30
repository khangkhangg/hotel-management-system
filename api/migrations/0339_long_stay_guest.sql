-- +goose Up
-- A guest can say a bill was sent. It records the day and a note and changes no status.
alter table billing_period add column guest_sent_on date, add column guest_sent_note text not null default '';
-- A whole stay link opens until 60 days after move out, so date changes move its end too.
alter table manage_token add column whole_stay boolean not null default false;

-- +goose Down
alter table manage_token drop column whole_stay;
alter table billing_period drop column guest_sent_note, drop column guest_sent_on;

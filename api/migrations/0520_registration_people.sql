-- +goose Up
-- One record per guest of a stay, told apart by the document number. ID photos are deleted some days after check-out.
alter table stay_registration drop constraint stay_registration_property_id_reservation_id_key;
create unique index stay_registration_person_idx on stay_registration (property_id, reservation_id, upper(document_number));
grant delete on stay_registration to app;
alter table property add column id_photo_days int not null default 30 check (id_photo_days between 0 and 365);
alter table reservation add column checked_out_at timestamptz;

-- +goose Down
alter table reservation drop column checked_out_at;
alter table property drop column id_photo_days;
revoke delete on stay_registration from app;
drop index stay_registration_person_idx;
-- Fails while a stay has 2 or more people, so going down never deletes a legal record.
alter table stay_registration add constraint stay_registration_property_id_reservation_id_key unique (property_id, reservation_id);

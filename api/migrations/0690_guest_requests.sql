-- +goose Up
-- What the guest typed on the booking form: special requests and the time they expect to arrive (HH:MM, or empty).
alter table reservation
	add column guest_requests text not null default '' check (char_length(guest_requests) <= 1000),
	add column arrival_time text not null default '' check (arrival_time = '' or arrival_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$');

-- +goose Down
alter table reservation drop column arrival_time, drop column guest_requests;

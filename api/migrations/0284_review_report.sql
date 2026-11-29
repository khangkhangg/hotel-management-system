-- +goose Up
alter table review
	add column source text not null default 'booking_page' check (source in ('booking_page', 'booking_com')), -- where the guest wrote it; a reply to a channel review is sent, not published
	add column reported_reason text check (reported_reason in ('abuse', 'private_data', 'not_about_stay'));

-- +goose Down
alter table review drop column reported_reason, drop column source;

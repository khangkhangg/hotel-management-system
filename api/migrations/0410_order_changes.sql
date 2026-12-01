-- +goose Up
-- Charges taken off the bill are new lines that point at the line they reverse (room packages plan, task 13).
-- by_stay marks the ones a stay change made, which an undone change puts back. offer_room and offer_nights
-- mark a room offer's added price, with 0 nights for a price per stay.
alter table folio_line add column reverses uuid references folio_line (id),
	add column meal_order_id uuid references meal_order (id),
	add column by_stay boolean not null default false,
	add column offer_room uuid references reservation_room (id),
	add column offer_nights integer;
create index folio_line_reverses_idx on folio_line (reverses) where reverses is not null;

-- Orders a stay change cancelled, so undoing the change brings back only those.
alter table meal_order add column dropped_by_stay boolean not null default false;

-- +goose Down
alter table meal_order drop column dropped_by_stay;
alter table folio_line drop column reverses, drop column meal_order_id, drop column by_stay,
	drop column offer_room, drop column offer_nights;

-- +goose Up
-- An extra can count as a meal (its slot is meal_slot, its dish is meal_dish_id) and can ask the hotel to arrange it.
alter table extra add column meal_dish_id uuid, add column needs_arranging boolean not null default false,
	add constraint extra_meal_dish_fk foreign key (meal_dish_id, organization_id) references dish (id, organization_id);
-- A request made when the extra was booked points at the bill line it put on the stay.
alter table service_request add column folio_line_id uuid;
alter table reservation_meal drop constraint reservation_meal_source_check,
	add constraint reservation_meal_source_check check (source in ('plan', 'offer', 'extra'));

-- +goose Down
delete from reservation_meal where source = 'extra';
alter table reservation_meal drop constraint reservation_meal_source_check,
	add constraint reservation_meal_source_check check (source in ('plan', 'offer'));
alter table service_request drop column folio_line_id;
alter table extra drop constraint extra_meal_dish_fk, drop column needs_arranging, drop column meal_dish_id;

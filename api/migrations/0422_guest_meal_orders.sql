-- +goose Up
-- Guests order on their manage page (room packages plan, task 20). A package can wait for staff and can run out.
alter table extra add column needs_approval boolean not null default false,
	add column daily_limit integer check (daily_limit between 1 and 10000);
-- names the guest reads, by language
alter table dish add column names jsonb not null default '{}';
-- ask is what a guest's request will charge once accepted. It is null on every other order.
alter table meal_order add column ask jsonb, add column declined boolean not null default false;

-- +goose Down
alter table meal_order drop column ask, drop column declined;
alter table dish drop column names;
alter table extra drop column needs_approval, drop column daily_limit;

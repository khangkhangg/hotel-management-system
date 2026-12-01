-- +goose Up
-- Null means an ingredient had no price at the sale, so the cost is unknown. 0 would overstate the margin.
alter table extra_sale alter column cost drop not null;

-- +goose Down
alter table extra_sale no force row level security;
update extra_sale set cost = 0 where cost is null;
alter table extra_sale alter column cost set not null;
alter table extra_sale force row level security;

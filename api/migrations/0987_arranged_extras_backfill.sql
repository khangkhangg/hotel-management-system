-- +goose Up
-- Tours and transfers the hotel sold before the flag existed are arranged by the hotel too.
update extra set needs_arranging = true where not needs_arranging and (kind = 'tour' or name ~* '(airport|transfer|shuttle|pick-?up)');

-- +goose Down
select 1;

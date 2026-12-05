-- +goose Up
-- A front desk can take a booking out of a group when a wrong code was linked.
grant delete on group_booking_stay to app;

-- +goose Down
revoke delete on group_booking_stay from app;

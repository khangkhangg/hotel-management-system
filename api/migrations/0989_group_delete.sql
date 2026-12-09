-- +goose Up
grant delete on group_booking to app;

-- +goose Down
revoke delete on group_booking from app;

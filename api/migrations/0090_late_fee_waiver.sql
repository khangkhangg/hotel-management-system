-- +goose Up
-- A manager can waive the late check-out fee for one booking. The reason is required and kept with the booking.
alter table reservation add column late_fee_waived_reason text, add column late_fee_waived_by uuid references app_user (id);

-- +goose Down
alter table reservation drop column late_fee_waived_by, drop column late_fee_waived_reason;

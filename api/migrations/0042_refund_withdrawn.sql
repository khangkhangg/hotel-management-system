-- +goose Up
-- A refund request the requester took back is closed as withdrawn, so a list can tell it from one a manager refused.
alter table refund drop constraint refund_status_check;
alter table refund add constraint refund_status_check check (status in ('pending', 'done', 'rejected', 'withdrawn'));

-- +goose Down
update refund set status = 'rejected' where status = 'withdrawn';
alter table refund drop constraint refund_status_check;
alter table refund add constraint refund_status_check check (status in ('pending', 'done', 'rejected'));

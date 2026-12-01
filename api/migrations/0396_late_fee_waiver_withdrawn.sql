-- +goose Up
-- A request its asker took back is closed as withdrawn, so a new one can be asked.
alter table late_fee_waiver drop constraint late_fee_waiver_status_check;
alter table late_fee_waiver add constraint late_fee_waiver_status_check check (status in ('pending', 'approved', 'rejected', 'withdrawn'));
drop index late_fee_waiver_one_idx;
create unique index late_fee_waiver_one_idx on late_fee_waiver (billing_period_id) where status in ('pending', 'approved');

-- +goose Down
drop index late_fee_waiver_one_idx;
update late_fee_waiver set status = 'rejected' where status = 'withdrawn';
create unique index late_fee_waiver_one_idx on late_fee_waiver (billing_period_id) where status <> 'rejected';
alter table late_fee_waiver drop constraint late_fee_waiver_status_check;
alter table late_fee_waiver add constraint late_fee_waiver_status_check check (status in ('pending', 'approved', 'rejected'));

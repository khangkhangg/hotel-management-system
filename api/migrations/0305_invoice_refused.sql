-- +goose Up
-- A refused attempt is kept without a number. The number is given only when the provider accepts.
alter table invoice alter column number drop not null;
alter table invoice drop constraint invoice_status_check;
alter table invoice add constraint invoice_status_check check (status in ('issued', 'voided', 'fixed', 'refused'));
alter table invoice add column refused_reason text not null default '';

-- +goose Down
delete from invoice_line where invoice_id in (select id from invoice where status = 'refused');
delete from invoice where status = 'refused';
alter table invoice drop column refused_reason;
alter table invoice drop constraint invoice_status_check;
alter table invoice add constraint invoice_status_check check (status in ('issued', 'voided', 'fixed'));
alter table invoice alter column number set not null;

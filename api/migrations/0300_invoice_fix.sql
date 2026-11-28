-- +goose Up
-- A fixed invoice stays in the list with its own number. It points at the invoice that replaced it.
alter table invoice drop constraint invoice_status_check;
alter table invoice add constraint invoice_status_check check (status in ('issued', 'voided', 'fixed'));
alter table invoice add column replaced_by uuid;

-- +goose Down
alter table invoice drop column replaced_by;
update invoice set status = 'voided' where status = 'fixed';
alter table invoice drop constraint invoice_status_check;
alter table invoice add constraint invoice_status_check check (status in ('issued', 'voided'));

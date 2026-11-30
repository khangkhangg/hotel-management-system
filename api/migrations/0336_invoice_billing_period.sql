-- +goose Up
-- A long stay gets one invoice per paid month. No period means a short stay's whole folio, or a
-- long stay's charges outside the monthly bills.
alter table invoice add column billing_period_id uuid,
  add foreign key (billing_period_id, organization_id) references billing_period (id, organization_id);
drop index invoice_one_active_idx;
create unique index invoice_one_active_idx on invoice (folio_id, billing_period_id) nulls not distinct where status = 'issued';

-- +goose Down
drop index invoice_one_active_idx;
alter table invoice drop column billing_period_id;
create unique index invoice_one_active_idx on invoice (folio_id) where status = 'issued';

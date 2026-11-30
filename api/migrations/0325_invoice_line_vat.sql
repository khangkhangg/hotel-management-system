-- +goose Up
-- The VAT rate a line was issued at. A night inside a VAT period (such as Tet) has the period's rate, the rest the hotel's.
alter table invoice_line add column vat_percent int not null default 0 check (vat_percent between 0 and 100);

-- +goose Down
alter table invoice_line drop column vat_percent;

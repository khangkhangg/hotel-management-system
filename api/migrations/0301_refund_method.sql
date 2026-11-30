-- +goose Up
-- A refund goes back the way the money came, so it keeps the method of its payment.
alter table refund add column method text;
update refund r set method = p.method from payment p where p.id = r.payment_id;
alter table refund alter column method set not null;

-- +goose Down
alter table refund drop column method;

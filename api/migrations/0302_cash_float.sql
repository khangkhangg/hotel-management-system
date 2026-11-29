-- +goose Up
-- Cash the tin starts each day with. Expected cash at the end of the day includes it.
alter table property add column cash_float bigint not null default 0 check (cash_float >= 0);

-- +goose Down
alter table property drop column cash_float;

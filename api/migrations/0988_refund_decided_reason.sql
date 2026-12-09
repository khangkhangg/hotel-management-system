-- +goose Up
alter table refund add column decided_reason text not null default '' check (char_length(decided_reason) <= 4000);

-- +goose Down
alter table refund drop column decided_reason;

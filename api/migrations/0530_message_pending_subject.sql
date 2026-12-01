-- +goose Up
-- New words wait here, beside pending_body, so the checked subject keeps going out too.
alter table message_text add column pending_subject text check (char_length(pending_subject) <= 200);

-- +goose Down
alter table message_text drop column pending_subject;

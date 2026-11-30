-- +goose Up
-- The words the desk passes to housekeeping from a guest's care needs. The table already has row level security.
alter table housekeeping_task add column note text not null default '' check (char_length(note) <= 1000);

-- +goose Down
alter table housekeeping_task drop column note;

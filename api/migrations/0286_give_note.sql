-- +goose Up
-- A person who gives an item to someone can leave a short message and the half-written reply with it.
alter table work_item_state
  add column give_note text not null default '' check (char_length(give_note) <= 300),
  add column draft text not null default '' check (char_length(draft) <= 2000);

-- +goose Down
alter table work_item_state drop column give_note, drop column draft;

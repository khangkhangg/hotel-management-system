-- +goose Up
-- The hotel's one channel_dirty row is marked at commit. Marked earlier, two changes of one hotel's inventory
-- deadlock: one holds the mark and wants a night, the other holds that night and wants the mark.
drop trigger inventory_marks_channel on inventory;
create constraint trigger inventory_marks_channel after insert or update of total, sold, blocked on inventory deferrable initially deferred for each row execute function inventory_marks_channel();

-- +goose Down
drop trigger inventory_marks_channel on inventory;
create trigger inventory_marks_channel after insert or update of total, sold, blocked on inventory for each row execute function inventory_marks_channel();

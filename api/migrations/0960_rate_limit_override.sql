-- +goose Up
-- Why a night was saved outside the room type's floor or ceiling. Null means it was inside the limits.
alter table rate add column limit_override_reason text check (limit_override_reason is null or char_length(limit_override_reason) <= 300);

-- +goose Down
alter table rate drop column limit_override_reason;

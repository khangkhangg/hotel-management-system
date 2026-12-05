-- +goose Up
-- Cap the fix note at 1000 characters, checked only when the text changes. A plain CHECK ... NOT VALID would
-- still reject every later update (even a status change) of an old long row, so this is a row trigger.
-- +goose StatementBegin
create function maintenance_ticket_resolution_cap() returns trigger language plpgsql as $$
begin
  if new.resolution is distinct from old.resolution and char_length(new.resolution) > 1000 then
    raise exception 'maintenance_ticket.resolution is over 1000 characters' using errcode = '23514', constraint = 'maintenance_ticket_resolution_len';
  end if;
  return new;
end $$;
-- +goose StatementEnd
create trigger maintenance_ticket_resolution_len before insert or update of resolution on maintenance_ticket
  for each row execute function maintenance_ticket_resolution_cap();

-- +goose Down
drop trigger maintenance_ticket_resolution_len on maintenance_ticket;
drop function maintenance_ticket_resolution_cap();

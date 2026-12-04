-- +goose Up
-- What a stay costs now: the folio lines when the folio exists (room nights, extras, tax), else the booked total.
-- One place, so the bookings list, the guest history and the export agree with the folio.
create function stay_total(rid uuid) returns bigint language sql stable as $$
	select coalesce((select sum(l.quantity * l.unit_price)::bigint from folio_line l join folio f on f.id = l.folio_id where f.reservation_id = rid),
	                (select total from reservation where id = rid))
$$;

-- +goose Down
drop function stay_total(uuid);

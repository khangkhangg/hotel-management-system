-- +goose Up
-- What a stay costs now: the folio lines when the folio exists (room nights, extras, tax), else the booked total.
-- A long stay is billed from its monthly rent, so it keeps its booked total.
-- One place, so the bookings list, the guest history and the export agree with the folio.
create function stay_total(rid uuid) returns bigint language sql stable as $$
	select case when exists (select 1 from long_stay p where p.reservation_id = rid) then (select total from reservation where id = rid) else coalesce((select sum(l.quantity * l.unit_price)::bigint from folio_line l join folio f on f.id = l.folio_id where f.reservation_id = rid),
	                (select total from reservation where id = rid)) end
$$;

-- +goose Down
drop function stay_total(uuid);

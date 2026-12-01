package booking

// SoldOnce is the SQL test that a night (n, of room rr) still counts as a room sold. A night left unused by an early
// move out counts until a later stay takes the same room that night.
const SoldOnce = `not (n.date >= upper(rr.stay) and exists (select 1 from reservation_room o
	join reservation_night m on m.reservation_room_id = o.id join reservation x2 on x2.id = o.reservation_id
	where o.room_id = rr.room_id and o.active and lower(o.stay) > lower(rr.stay) and m.date = n.date and x2.status not in ('cancelled', 'no_show')))`

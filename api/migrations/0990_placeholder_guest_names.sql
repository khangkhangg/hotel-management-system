-- +goose Up
-- Demo sales stays seeded earlier named every guest 'Imported guest', which reads as broken data in every language.
update guest g set name = (array['Anna Schmidt','Minh Tran','Lucas Martin','Yuki Sato','Emma Wilson','Hoa Nguyen','David Cohen','Mina Kim','Carlos Ruiz','Linh Pham','Oliver Brown','Chen Wei'])[1 + abs(hashtext(g.id::text) % 12)]
where g.name = 'Imported guest' and g.email is null and exists (select 1 from reservation r where r.guest_id = g.id and r.code like 'SRC-%');

-- +goose Down
select 1;

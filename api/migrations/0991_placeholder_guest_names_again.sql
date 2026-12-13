-- +goose Up
-- 0990 ran with no organization set, so forced row security hid every row from it and it renamed nobody.
alter table guest no force row level security;
alter table reservation no force row level security;
update guest g set name = (array['Anna Schmidt','Minh Tran','Lucas Martin','Yuki Sato','Emma Wilson','Hoa Nguyen','David Cohen','Mina Kim','Carlos Ruiz','Linh Pham','Oliver Brown','Chen Wei'])[1 + abs(hashtext(g.id::text) % 12)]
where g.name = 'Imported guest' and g.email is null and exists (select 1 from reservation r where r.guest_id = g.id and r.code like 'SRC-%');
alter table guest force row level security;
alter table reservation force row level security;

-- +goose Down
select 1;

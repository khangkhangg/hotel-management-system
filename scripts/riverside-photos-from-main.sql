-- One-off: give the demo hotel (Riverside) the owner's own pictures from Main, and a phone and email.
-- Run on spo2x as the database owner, which skips row security:
--   sudo -u postgres psql -X -v ON_ERROR_STOP=1 hotel_pms -f riverside-photos-from-main.sql
-- Safe to run again: it replaces Riverside's gallery and room pictures each time.
-- The nightly demo reset (3 am hotel time) deletes them, so this lasts until then.
-- Main's pictures stay as they are. Pictures are matched by room type name.
begin;

do $$
begin
  if (select count(*) from property where slug in ('main-hotel', 'hotel-riverside-da-nang')) <> 2 then
    raise exception 'need both main-hotel and hotel-riverside-da-nang';
  end if;
end $$;

create temp table pair on commit drop as
select m.id as main_id, r.id as riv_id, r.organization_id as riv_org
from property m, property r
where m.slug = 'main-hotel' and r.slug = 'hotel-riverside-da-nang';

delete from property_photo where property_id = (select riv_id from pair) and kind in ('gallery', 'room');

insert into property_photo (id, organization_id, property_id, kind, content_type, caption, data, created_at, cover, room_type_id, width, height)
select gen_random_uuid(), p.riv_org, p.riv_id, s.kind, s.content_type, s.caption, s.data, s.created_at, s.cover, null, s.width, s.height
from pair p join property_photo s on s.property_id = p.main_id and s.kind = 'gallery';

insert into property_photo (id, organization_id, property_id, kind, content_type, caption, data, created_at, cover, room_type_id, width, height)
select gen_random_uuid(), p.riv_org, p.riv_id, 'room', s.content_type, s.caption, s.data, s.created_at, s.cover, rr.id, s.width, s.height
from pair p
join (values ('Deluxe', 'Deluxe River View'), ('Suite', 'Riverside Suite'), ('Standard', 'Standard City View')) as m(main_name, riv_name) on true
join room_type mr on mr.property_id = p.main_id and mr.name = m.main_name
join room_type rr on rr.property_id = p.riv_id and rr.name = m.riv_name
join property_photo s on s.room_type_id = mr.id and s.kind = 'room';

update property set contact_phone = '+84 90 000 0001', contact_email = 'desk@riverside.invalid'
where id = (select riv_id from pair) and coalesce(contact_phone, '') = '';

update property_photo set caption = replace(caption, 'Main hotel', 'Hotel Riverside') where property_id = (select riv_id from pair) and caption like '%Main hotel%';

select kind, count(*) from property_photo where property_id = (select riv_id from pair) group by kind order by kind;
commit;

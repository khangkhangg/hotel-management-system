-- +goose Up
-- The nightly reset of the demo hotel: removes every row of the demo organization (and only that one) so the seed can put it back.
-- It runs as the table owner because the app role may not delete some tables (the audit trail, memberships). It takes no argument,
-- so it can only ever empty the demo organization. Tables are emptied in passes: one that is still referenced waits for the next pass.
-- +goose StatementBegin
create function demo_reset() returns void
language plpgsql security definer set search_path = public, pg_temp as $$
declare
	org uuid := (select id from organization where is_demo);
	t text;
	left_ int;
	n int;
	pass int := 0;
begin
	if org is null then
		return;
	end if;
	perform set_config('app.org_id', org::text, true);
	delete from session where user_id in (select user_id from membership where organization_id = org);
	loop
		pass := pass + 1;
		left_ := 0;
		for t in select c.table_name from information_schema.columns c join information_schema.tables x
				on x.table_schema = c.table_schema and x.table_name = c.table_name and x.table_type = 'BASE TABLE'
				where c.table_schema = 'public' and c.column_name = 'organization_id' loop
			begin
				execute format('delete from %I where organization_id = $1', t) using org;
				execute format('select count(*) from %I where organization_id = $1', t) into n using org;
				left_ := left_ + n;
			exception when foreign_key_violation then
				left_ := left_ + 1;
			end;
		end loop;
		exit when left_ = 0 or pass >= 40;
	end loop;
	if left_ > 0 then
		raise exception 'demo_reset: rows of the demo organization remain after % passes', pass;
	end if;
end
$$;
-- +goose StatementEnd
revoke all on function demo_reset() from public;
grant execute on function demo_reset() to app;

-- +goose Down
drop function demo_reset();

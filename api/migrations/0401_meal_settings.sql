-- +goose Up
-- A hotel's changes to its country pack's meal rules (room packages plan, task 2).
create table meal_settings (
  property_id uuid primary key,
  organization_id uuid not null references organization (id),
  overrides jsonb not null default '{}',
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- Only meal times that differ from the pack have a row. A null cut-off is midnight before.
create table meal_slot (
  property_id uuid not null,
  organization_id uuid not null references organization (id),
  slot text not null check (slot in ('breakfast', 'lunch', 'dinner')),
  starts text not null,
  ends text not null,
  cutoff_hours integer check (cutoff_hours between 0 and 168),
  primary key (property_id, slot),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['meal_settings', 'meal_slot'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
      with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
    execute format('grant select, insert, update on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd
grant delete on meal_slot to app; -- a meal time put back to the pack's loses its row
grant delete on notification to app; -- someone who becomes a cook loses messages that can name a guest

-- +goose Down
revoke delete on notification from app;
drop table meal_slot, meal_settings;

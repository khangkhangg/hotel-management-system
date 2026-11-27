-- +goose Up
-- A season the owner raises prices for, as a percent on top of today's price (Tet, a fair week).
-- The pricing engine checks it against the ceiling only.
create table pricing_season (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  name text not null check (btrim(name) <> ''),
  starts_on date not null,
  ends_on date not null check (ends_on >= starts_on),
  percent integer not null check (percent between 1 and 100),
  created_at timestamptz not null default now(),
  foreign key (property_id, organization_id) references property (id, organization_id)
);
create index pricing_season_property_idx on pricing_season (property_id, starts_on);

-- One row per engine run, so a property is checked once a day and the page can say when.
create table pricing_engine_run (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  ran_at timestamptz not null,
  written integer not null check (written >= 0),
  foreign key (property_id, organization_id) references property (id, organization_id)
);
create index pricing_engine_run_idx on pricing_engine_run (property_id, ran_at desc);

-- +goose StatementBegin
do $$ declare t text; begin
  foreach t in array array['pricing_season', 'pricing_engine_run'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid) with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
  end loop;
end $$;
-- +goose StatementEnd
grant select, insert, delete on pricing_season to app;
grant select, insert on pricing_engine_run to app;

-- +goose Down
drop table pricing_engine_run;
drop table pricing_season;

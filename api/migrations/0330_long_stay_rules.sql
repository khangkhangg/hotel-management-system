-- +goose Up
-- Long stay settings. A hotel starts from its country pack and stores only the values it changed.
alter table property add column region text not null default '';

create table long_stay_rules (
  property_id uuid primary key,
  organization_id uuid not null references organization (id),
  overrides jsonb not null default '{}',
  foreign key (property_id, organization_id) references property (id, organization_id) on delete cascade
);

-- Tax rules that change after N nights. Seeded rows live in the app and get a row here only once the hotel touches them.
create table long_stay_tax_rule (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  seed_key text,
  country char(2) not null check (country ~ '^[A-Z]{2}$'),
  region text not null default '',
  tax_name text not null check (btrim(tax_name) <> ''),
  threshold int not null check (threshold > 0),
  unit text not null check (unit in ('nights', 'months')),
  effect text not null check (effect in ('exempt', 'reduced', 'cap_nights')),
  agreement boolean not null,
  refund boolean not null,
  active_from date, -- null means switched off
  unique (id, organization_id),
  unique (organization_id, seed_key)
);
create unique index long_stay_tax_rule_active_idx on long_stay_tax_rule (organization_id, country, lower(region), lower(tax_name)) where active_from is not null;

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['long_stay_rules', 'long_stay_tax_rule'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format('create policy %I on %I using (organization_id = nullif(current_setting(''app.org_id'', true), '''')::uuid) with check (organization_id = nullif(current_setting(''app.org_id'', true), '''')::uuid)', t || '_isolation', t);
    execute format('grant select, insert, update on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table long_stay_tax_rule;
drop table long_stay_rules;
alter table property drop column region;

-- +goose Up
-- Ingredients and dishes (room packages plan, task 3). Quantities and pack sizes are thousandths of the unit.
create table ingredient (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  name text not null check (btrim(name) <> ''),
  kind text not null check (kind in ('food', 'other')),
  unit text not null check (unit in ('kg', 'l', 'each')),
  pack_size bigint not null check (pack_size between 1 and 1000000000),
  unit_cost bigint check (unit_cost between 0 and 1000000000), -- null until someone who sees prices enters it
  grade text not null default '' check (grade in ('', 'A', 'B')),
  quality_note text not null default '',
  unique (id, organization_id),
  foreign key (property_id, organization_id) references property (id, organization_id)
);
create unique index ingredient_name_idx on ingredient (property_id, lower(name));

create table dish (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  name text not null check (btrim(name) <> ''),
  allergens text[] not null default '{}',
  allergens_recorded boolean not null default false, -- true with no allergens means "none of these"
  tags text[] not null default '{}',
  in_use boolean not null default true,
  photo bytea,
  photo_type text,
  unique (id, organization_id),
  foreign key (property_id, organization_id) references property (id, organization_id)
);
create unique index dish_name_idx on dish (property_id, lower(name));

create table recipe_line (
  organization_id uuid not null references organization (id),
  dish_id uuid not null,
  ingredient_id uuid not null,
  quantity bigint not null check (quantity between 1 and 100000000), -- per portion
  position integer not null,
  primary key (dish_id, ingredient_id),
  foreign key (dish_id, organization_id) references dish (id, organization_id),
  foreign key (ingredient_id, organization_id) references ingredient (id, organization_id)
);

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['ingredient', 'dish', 'recipe_line'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
      with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
    execute format('grant select, insert, update on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd
grant delete on recipe_line to app; -- saving a recipe replaces its lines, which carry no money

-- +goose Down
drop table recipe_line, dish, ingredient;

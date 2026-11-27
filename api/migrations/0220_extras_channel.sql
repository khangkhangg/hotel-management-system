-- +goose Up
-- What an extra costs the hotel, the price each seller pays, packages, and what each sale earned (spec 07, extras board).
alter table extra add column cost bigint not null default 0 check (cost >= 0);

-- A row only where a seller differs from the base: no price means the base price, not sold hides the extra there.
create table extra_channel_price (
  extra_id uuid not null,
  sales_channel_id uuid not null references sales_channel (id) on delete cascade,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  price bigint check (price > 0),
  sold boolean not null default true,
  primary key (extra_id, sales_channel_id),
  foreign key (extra_id) references extra (id) on delete cascade,
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- A package: the guest sees one price, the folio shows the parts.
create table extra_package (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  name text not null check (btrim(name) <> ''),
  sales_channel_id uuid references sales_channel (id) on delete set null,
  rate_plan_id uuid,
  nights integer not null check (nights >= 1),
  room_price bigint not null check (room_price >= 0),
  guest_price bigint not null check (guest_price > 0),
  active boolean not null default true,
  created_at timestamptz not null default now(),
  foreign key (property_id, organization_id) references property (id, organization_id),
  foreign key (rate_plan_id, organization_id) references rate_plan (id, organization_id),
  unique (property_id, name),
  check (guest_price >= room_price)
);

create table extra_package_item (
  package_id uuid not null references extra_package (id) on delete cascade,
  extra_id uuid not null references extra (id),
  organization_id uuid not null references organization (id),
  quantity integer not null check (quantity between 1 and 100),
  primary key (package_id, extra_id)
);

-- One row per extra folio line: the cost, commission and source as they were at the moment of sale.
create table extra_sale (
  folio_line_id uuid primary key references folio_line (id) on delete cascade,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  reservation_id uuid not null,
  extra_id uuid not null references extra (id),
  package_id uuid references extra_package (id) on delete set null,
  source text not null,
  quantity integer not null,
  amount bigint not null,
  cost bigint not null,
  commission bigint not null,
  sold_at timestamptz not null,
  foreign key (property_id, organization_id) references property (id, organization_id)
);
create index extra_sale_property_idx on extra_sale (property_id, sold_at);

-- +goose StatementBegin
do $$ declare t text; begin
  foreach t in array array['extra_channel_price', 'extra_package', 'extra_package_item', 'extra_sale'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
      with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
    execute format('grant select, insert, update, delete on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table extra_sale;
drop table extra_package_item;
drop table extra_package;
drop table extra_channel_price;
alter table extra drop column cost;

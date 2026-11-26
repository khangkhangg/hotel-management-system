-- +goose Up
-- Tax invoices. The seller is the hotel's legal entity; the VAT rate is per property (8 percent
-- by default). An invoice keeps its own copy of the seller and the rate, so changing the
-- settings later never rewrites an invoice that was issued.
alter table property
  add column seller_legal_name text not null default '',
  add column seller_tax_code text not null default '',
  add column seller_address text not null default '',
  add column vat_percent integer not null default 8 check (vat_percent between 0 and 100);

-- The last number given per property. It is updated in the same transaction as the invoice, so a
-- failed issue gives the number back and the sequence has no gaps.
create table invoice_counter (
  property_id uuid primary key,
  organization_id uuid not null references organization (id),
  last_number integer not null,
  foreign key (property_id, organization_id) references property (id, organization_id)
);

create table invoice (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  property_id uuid not null,
  folio_id uuid not null,
  reservation_id uuid not null,
  number integer not null check (number > 0),
  status text not null default 'issued' check (status in ('issued', 'voided')),
  buyer_name text not null check (btrim(buyer_name) <> ''),
  buyer_tax_code text not null default '',
  buyer_address text not null default '',
  seller_legal_name text not null,
  seller_tax_code text not null,
  seller_address text not null,
  vat_percent integer not null check (vat_percent between 0 and 100),
  currency char(3) not null,
  net bigint not null,
  vat bigint not null,
  total bigint not null,
  -- The legal invoice is issued in the provider's portal; its number and series are kept here.
  external_number text not null default '',
  external_series text not null default '',
  void_reason text not null default '',
  voided_by uuid references app_user (id),
  voided_at timestamptz,
  issued_by uuid references app_user (id),
  issued_at timestamptz not null,
  unique (property_id, number),
  unique (id, organization_id),
  foreign key (property_id, organization_id) references property (id, organization_id),
  foreign key (folio_id, organization_id) references folio (id, organization_id),
  foreign key (reservation_id, organization_id) references reservation (id, organization_id)
);
create unique index invoice_one_active_idx on invoice (folio_id) where status = 'issued';

-- The lines are copied from the folio when the invoice is issued. Amounts include VAT; net and
-- vat are the same amount split apart.
create table invoice_line (
  invoice_id uuid not null,
  organization_id uuid not null references organization (id),
  position integer not null,
  description text not null,
  quantity integer not null,
  amount bigint not null,
  net bigint not null,
  vat bigint not null,
  primary key (invoice_id, position),
  foreign key (invoice_id, organization_id) references invoice (id, organization_id)
);

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['invoice_counter', 'invoice', 'invoice_line'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
      with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
    execute format('grant select, insert, update on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table invoice_line, invoice, invoice_counter;
alter table property drop column vat_percent, drop column seller_address, drop column seller_tax_code, drop column seller_legal_name;

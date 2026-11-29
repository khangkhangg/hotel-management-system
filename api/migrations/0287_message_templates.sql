-- +goose Up
-- The words a hotel sends. A template holds one text per language. A person checks each text before an automatic message may switch on.
create table message_template (
  id uuid primary key,
  organization_id uuid not null references organization(id),
  property_id uuid not null,
  name text not null check (btrim(name) <> '' and char_length(name) <= 80),
  rule_kind text check (rule_kind in ('booking_confirmation', 'checkin_invite', 'reconfirm', 'room_ready', 'review_request', 'waiting_list')),
  whatsapp text not null default 'none' check (whatsapp in ('none', 'pending', 'approved')),
  updated_at timestamptz not null,
  unique (property_id, rule_kind),
  unique (id, organization_id),
  foreign key (property_id, organization_id) references property (id, organization_id)
);

-- A WhatsApp text must be approved before it goes out, so the new words wait in pending_body and the old text in body keeps going out.
create table message_text (
  template_id uuid not null,
  organization_id uuid not null references organization(id),
  language text not null check (language in ('en', 'vi', 'ru', 'pt', 'es', 'fr', 'zh-Hans', 'hi', 'ar', 'bn', 'ur')),
  subject text not null check (char_length(subject) <= 200),
  body text not null check (btrim(body) <> '' and char_length(body) <= 2000),
  pending_body text check (char_length(pending_body) <= 2000),
  updated_by_name text not null default '',
  checked_by_name text,
  checked_at timestamptz,
  updated_at timestamptz not null,
  primary key (template_id, language),
  foreign key (template_id, organization_id) references message_template (id, organization_id) on delete cascade
);

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['message_template', 'message_text'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid) with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
    execute format('grant select, insert, update, delete on %I to app', t);
  end loop;
end $$;
-- +goose StatementEnd

-- +goose Down
drop table message_text;
drop table message_template;

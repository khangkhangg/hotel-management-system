-- +goose Up
-- A note on a guest keeps who wrote it and when.
create table guest_note (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  guest_id uuid not null,
  author_id uuid not null references app_user (id),
  body text not null check (btrim(body) <> '' and char_length(body) <= 2000),
  created_at timestamptz not null,
  foreign key (guest_id, organization_id) references guest (id, organization_id),
  unique (id, organization_id)
);
create index guest_note_guest_idx on guest_note (guest_id, created_at desc);

-- One row per merge. It holds what the undo needs for 24 hours: the dropped guest and the rows that moved.
create table guest_merge (
  id uuid primary key,
  organization_id uuid not null references organization (id),
  kept_id uuid not null,
  dropped jsonb not null,
  reservation_ids uuid[] not null,
  note_ids uuid[] not null,
  kept_notes text not null,
  merged_by uuid not null references app_user (id),
  merged_at timestamptz not null,
  undone_at timestamptz,
  foreign key (kept_id, organization_id) references guest (id, organization_id) on delete cascade
);
create index guest_merge_kept_idx on guest_merge (kept_id, merged_at desc);

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['guest_note', 'guest_merge'] loop
    execute format('alter table %I enable row level security', t);
    execute format('alter table %I force row level security', t);
    execute format($p$create policy %I on %I using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
      with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)$p$, t || '_isolation', t);
  end loop;
end $$;
-- +goose StatementEnd
grant select, insert, update, delete on guest_note to app;
grant select, insert, update, delete on guest_merge to app;

-- +goose Down
drop table guest_merge;
drop table guest_note;

-- +goose Up
-- Guest data choices of the hotel group. Guests belong to the organization, so the choice does too.
create table guest_settings (
  organization_id uuid primary key references organization (id),
  forget_enabled boolean not null default true
);

-- +goose StatementBegin
do $$
begin
  alter table guest_settings enable row level security;
  alter table guest_settings force row level security;
  create policy guest_settings_isolation on guest_settings
    using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
    with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
end $$;
-- +goose StatementEnd

grant select, insert, update on guest_settings to app;

-- +goose Down
drop table guest_settings;

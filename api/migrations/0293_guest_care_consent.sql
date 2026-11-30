-- +goose Up
-- What the desk was told about a guest's needs, and whether the guest agreed to marketing.
alter table guest add column care_needs text not null default '' check (char_length(care_needs) <= 1000);
alter table guest add column marketing_consent boolean not null default false;

-- +goose Down
alter table guest drop column marketing_consent;
alter table guest drop column care_needs;

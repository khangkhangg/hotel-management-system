-- +goose Up
-- What waits for an owner or manager (room packages plan, task 17). Rows are answered, never deleted.
create table approval_request (
    id uuid primary key,
    organization_id uuid not null references organization (id),
    property_id uuid not null,
    kind text not null check (kind in ('purchase', 'large_order', 'dish_cost', 'margin')),
    target text not null, -- what is asked about, so 1 thing has 1 open request
    approver text not null check (approver in ('owner', 'manager')),
    stand_in uuid references app_user (id), -- null when there is none, or when it is the requester
    passed_at timestamptz, -- when the unanswered request went to the stand-in
    figures jsonb not null, -- what the approver reads. No guest names, so erasing a guest leaves nothing here
    change jsonb not null default '{}', -- what approving does
    requested_by uuid not null references app_user (id),
    created_at timestamptz not null,
    decide_by timestamptz not null,
    lapses_at timestamptz, -- large orders only
    status text not null default 'pending' check (status in ('pending', 'approved', 'rejected', 'lapsed', 'withdrawn')),
    decided_by uuid references app_user (id),
    decided_at timestamptz,
    reason text not null default '',
    told_at timestamptz, -- the front desk told the guest about a rejected or lapsed order
    unique (id, organization_id),
    foreign key (property_id, organization_id) references property (id, organization_id)
);
create unique index approval_request_open_idx on approval_request (property_id, kind, target) where status = 'pending';

alter table approval_request enable row level security;
alter table approval_request force row level security;
create policy approval_request_isolation on approval_request using (organization_id = nullif(current_setting('app.org_id', true), '')::uuid)
    with check (organization_id = nullif(current_setting('app.org_id', true), '')::uuid);
grant select, insert, update on approval_request to app;

-- held_amount is what a waiting order will charge, so money limits count it before the charge exists
alter table meal_order add column approval_id uuid, add column held_amount bigint not null default 0,
    add foreign key (approval_id, organization_id) references approval_request (id, organization_id);

-- +goose Down
alter table meal_order drop column approval_id, drop column held_amount;
drop table approval_request;

-- +goose Up
-- The sixth role, for the kitchen (room packages plan, task 1).
alter table membership drop constraint membership_role_check,
    add constraint membership_role_check check (role in ('owner', 'manager', 'front_desk', 'revenue', 'housekeeping', 'kitchen'));
alter table session drop constraint session_view_as_check,
    add constraint session_view_as_check check (view_as in ('', 'manager', 'front_desk', 'revenue', 'housekeeping', 'kitchen'));
alter table invite drop constraint invite_role_check,
    add constraint invite_role_check check (role in ('owner', 'manager', 'front_desk', 'revenue', 'housekeeping', 'kitchen'));

-- +goose Down
alter table invite drop constraint invite_role_check,
    add constraint invite_role_check check (role in ('owner', 'manager', 'front_desk', 'revenue', 'housekeeping'));
alter table session drop constraint session_view_as_check,
    add constraint session_view_as_check check (view_as in ('', 'manager', 'front_desk', 'revenue', 'housekeeping'));
alter table membership drop constraint membership_role_check,
    add constraint membership_role_check check (role in ('owner', 'manager', 'front_desk', 'revenue', 'housekeeping'));

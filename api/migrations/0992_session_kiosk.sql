-- +goose Up
-- A session on the desk tablet stays there until a PIN leaves the kiosk, whatever address is typed.
alter table session add column kiosk boolean not null default false;

-- +goose Down
alter table session drop column kiosk;

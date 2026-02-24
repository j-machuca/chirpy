-- +goose Up
create table refresh_tokens(
    token varchar primary key,
    created_at timestamp not null,
    updated_at timestamp not null,
    user_id uuid not null,
    expires_at timestamp not null,
    revoked_at timestamp
);
-- +goose Down
drop table refresh_tokens;
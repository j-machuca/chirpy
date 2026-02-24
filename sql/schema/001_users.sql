-- +goose Up
create table users(
    id uuid primary key not null,
    created_at timestamp not null,
    updated_at timestamp not null,
    email text unique not null
);

-- +goose Down
drop table users;
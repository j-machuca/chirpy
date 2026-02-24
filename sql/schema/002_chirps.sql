-- +goose Up
CREATE TABLE CHIRPS(
    id uuid primary key default gen_random_uuid(),
    created_at timestamp default Now() not null,
    updated_at timestamp default Now() not null,
    body varchar not null,
    user_id uuid not null,
    constraint fk_chirp_user
    foreign key (user_id)
    references users(id) on delete cascade
);

-- +goose Down
drop table chirps;
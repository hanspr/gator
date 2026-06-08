-- +goose Up
create table feeds (id uuid primary key,created_at timestamp not null,updated_at timestamp not null, name varchar default '' not null,url varchar default '' not null unique,user_id uuid not null references users(id) on delete cascade);

-- +goose Down
DROP TABLE feeds;

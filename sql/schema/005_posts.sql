-- +goose Up
create table posts(
id uuid primary key,
created_at timestamp not null,
updated_at timestamp not null,
title varchar not null,
url varchar not null unique,
description varchar not null default '',
published_at timestamp not null,
feed_id uuid not null references feeds(id) on delete cascade
);

-- +goose Down
drop table posts;

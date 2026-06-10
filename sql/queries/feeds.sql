-- name: AddFeed :one
insert into feeds (id,created_at,updated_at,name,url,user_id) values ($1,$2,$3,$4,$5,$6) returning *;
-- name: GetFeed :one
select * from feeds where url=$1;
-- name: GetFeedsFromUser :many
select * from feeds where user_id=$1;
-- name: GetAllFeeds :many
select feeds.name,feeds.url,users.name as user_name from feeds,users where feeds.user_id=users.id;
-- name: MarkFeedFetched :exec
update feeds set last_fetched_at=current_timestamp,updated_at=current_timestamp where id=$1;
-- name: GetNextFeedToFetch :one
select * from feeds order by last_fetched_at nulls first limit 1;

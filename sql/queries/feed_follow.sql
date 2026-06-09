-- name: CreateFeedFollow :one
with inserted_feed_follow as (insert into feed_follows (id,created_at,updated_at,user_id,feed_id) values ($1,$2,$3,$4,$5) returning *)
select inserted_feed_follow.*,feeds.name as feed_name,users.name as user_name from inserted_feed_follow,users,feeds where
inserted_feed_follow.user_id=users.id and inserted_feed_follow.feed_id=feeds.id;
-- name: GetFeedFollowsForUser :many
select feed_follows.*,users.name as user_name,feeds.name as feed_name from feed_follows,feeds,users where feed_follows.user_id=users.id and feed_follows.feed_id=feeds.id and users.id=$1;
-- name: RemoveFeedFollow :exec
delete from feed_follows where user_id=$1 and feed_id=$2;

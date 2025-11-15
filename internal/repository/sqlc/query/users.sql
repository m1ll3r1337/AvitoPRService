-- name: CreateUser :one
INSERT INTO users (id, username, team_name, is_active)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: GetUser :one
SELECT *
FROM users
WHERE id = $1;

-- name: CreateOrUpdateUser :one
INSERT INTO users (id, username, team_name, is_active)
VALUES ($1, $2, $3, $4)
    ON CONFLICT (id) DO UPDATE
                            SET username = $2,
                            team_name = $3,
                            is_active = $4
                            RETURNING *;

-- name: UpdateUser :one
UPDATE users
SET username  = $2,
    team_name = $3
WHERE id = $1 RETURNING *;

-- name: SetUserIsActive :one
UPDATE users
SET is_active = $2
WHERE id = $1 RETURNING *;

-- name: GetActiveTeamMembers :many
SELECT *
FROM users
WHERE team_name = $1
  AND is_active = true
  AND id != $2;

-- name: GetUserPRsAsReviewer :many
SELECT pr.*
FROM pull_requests pr
         JOIN pull_request_reviewers prr ON pr.id = prr.pr_id
WHERE prr.user_id = $1;
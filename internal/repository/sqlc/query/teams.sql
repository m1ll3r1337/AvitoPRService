-- name: CreateTeam :one
INSERT INTO teams (name)
VALUES ($1) RETURNING *;

-- name: GetTeamWithUsers :many
SELECT
   u.*
FROM teams t
         JOIN users u ON t.name = u.team_name
WHERE t.name = $1
ORDER BY u.username;
-- name: CreatePR :one
INSERT INTO pull_requests (id, name, author_id, status)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: GetPR :one
SELECT *
FROM pull_requests
WHERE id = $1;

-- name: UpdatePRStatus :one
UPDATE pull_requests
SET status = $2
WHERE id = $1 RETURNING *;

-- name: AssignReviewer :exec
INSERT INTO pull_request_reviewers (pr_id, user_id)
VALUES ($1, $2);

-- name: GetPRReviewers :many
SELECT u.*
FROM users u
         JOIN pull_request_reviewers prr ON u.id = prr.user_id
WHERE prr.pr_id = $1;

-- name: SetNeedMoreReviewers :exec
UPDATE pull_requests
SET need_more_reviewers = $2
WHERE id = $1;

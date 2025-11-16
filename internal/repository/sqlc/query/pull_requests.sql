-- name: CreatePR :one
INSERT INTO pull_requests (id, name, author_id, status)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: GetPR :one
SELECT *
FROM pull_requests
WHERE id = $1;

-- name: UpdatePRStatus :exec
UPDATE pull_requests
SET status    = $2,
    merged_at = NOW()
WHERE id = $1
  AND merged_at IS NULL RETURNING *;

-- name: AssignReviewer :exec
INSERT INTO pull_request_reviewers (pr_id, user_id)
VALUES ($1, $2);

-- name: GetPRReviewers :many
SELECT prr.user_id
FROM pull_request_reviewers prr
WHERE prr.pr_id = $1;

-- name: SetNeedMoreReviewers :exec
UPDATE pull_requests
SET need_more_reviewers = $2
WHERE id = $1;

-- name: DeleteAssignment :exec
DELETE
FROM pull_request_reviewers
WHERE pr_id = $1
  AND user_id = $2;

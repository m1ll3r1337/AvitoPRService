-- +goose Up
-- +goose StatementBegin
CREATE TABLE "teams"
(
    "name" varchar(50) PRIMARY KEY
);

CREATE TABLE "users"
(
    "id"        varchar(50) PRIMARY KEY,
    "username"  varchar(50) NOT NULL,
    "team_name" varchar(50)  NOT NULL,
    "is_active" boolean      NOT NULL DEFAULT true
);

CREATE TABLE "pull_requests"
(
    "id"                  varchar(50) PRIMARY KEY,
    "name"                varchar(50) NOT NULL,
    "author_id"           varchar(50)  NOT NULL,
    "status"              varchar(10)  NOT NULL DEFAULT 'OPEN',
    "need_more_reviewers" boolean      NOT NULL DEFAULT false,
    "created_at"          timestamptz  NOT NULL DEFAULT (now()),
    "merged_at"           timestamptz
);

CREATE TABLE "pull_request_reviewers"
(
    "pr_id"   varchar(50) NOT NULL,
    "user_id" varchar(50) NOT NULL,
    PRIMARY KEY ("pr_id", "user_id")
);

ALTER TABLE "users"
    ADD FOREIGN KEY ("team_name") REFERENCES "teams" ("name");

ALTER TABLE "pull_requests"
    ADD FOREIGN KEY ("author_id") REFERENCES "users" ("id");

ALTER TABLE "pull_request_reviewers"
    ADD FOREIGN KEY ("pr_id") REFERENCES "pull_requests" ("id") ON DELETE CASCADE;

ALTER TABLE "pull_request_reviewers"
    ADD FOREIGN KEY ("user_id") REFERENCES "users" ("id");

ALTER TABLE "users"
    ADD FOREIGN KEY ("team_name") REFERENCES "users" ("id");

CREATE INDEX "idx_users_team_active" ON "users" ("team_name", "is_active");

CREATE INDEX "idx_pr_author_status" ON "pull_requests" ("author_id", "status");

CREATE INDEX "idx_reviewer_user" ON "pull_request_reviewers" ("user_id");
;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE pull_request_reviewers;
DROP TABLE pull_requests;
DROP TABLE users;
DROP TABLE teams;
-- +goose StatementEnd

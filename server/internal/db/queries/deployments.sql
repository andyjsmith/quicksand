CREATE TABLE "deployments" (
	"id" int8 GENERATED ALWAYS AS IDENTITY NOT NULL,
	"user_id" int8 NOT NULL,
	"template_id" int8 NOT NULL,
	"vmid" int8 NOT NULL,
	"task_id" text NOT NULL,
	"successful" bool NOT NULL,
	"completed" bool NOT NULL,
	"created_at" timestamp DEFAULT NOW() NOT NULL,
	CONSTRAINT "deployments_pk" PRIMARY KEY ("id"),
	CONSTRAINT "deployments_vmid_unique" UNIQUE ("vmid")
);

-- name: GetDeployment :one
SELECT * FROM deployments
WHERE id = $1
LIMIT 1;

-- name: GetUserDeployment :one
SELECT * FROM deployments
WHERE id = $1
AND user_id = $2
LIMIT 1;

-- name: ListDeployments :many
SELECT * FROM deployments;

-- name: ListUserDeployments :many
SELECT * FROM deployments
WHERE user_id = $1;

-- name: CreateDeployment :one
INSERT INTO deployments (
	user_id,
	template_id,
	vmid,
	task_id,
	successful,
	completed
) VALUES (
	$1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: DeleteDeployment :exec
DELETE FROM deployments
WHERE id = $1;

-- name: DeleteUserDeployment :exec
DELETE FROM deployments
WHERE id = $1
AND user_id = $2;

-- name: UpdateDeployment :one
UPDATE deployments
SET
	task_id = $2,
	successful = $3,
	completed = $4
WHERE id = $1
RETURNING *;
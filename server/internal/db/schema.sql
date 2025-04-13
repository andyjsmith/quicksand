CREATE TYPE "deployment_status" AS ENUM (
    'unknown',
    'deploying',
    'running',
    'deleting',
    'starting',
    'failed',
    'stopping',
    'stopped',
    'suspending',
    'suspended'
    );

CREATE TABLE "templates"
(
    "id"          uuid      NOT NULL DEFAULT gen_random_uuid(),
    "enabled"     boolean   NOT NULL,
    "vmid"        integer   NOT NULL,
    "name"        text      NOT NULL,
    "subtitle"    text      NOT NULL,
    "description" text      NOT NULL,
    "software"    text[]    NOT NULL,
    "icon"        text      NOT NULL,
    "iface"       text      NOT NULL,
    "username"    text      NOT NULL,
    "password"    text      NOT NULL,
    "created_at"  timestamp NOT NULL DEFAULT now(),
    "created_by"  uuid      NOT NULL,
    CONSTRAINT "templates_pk" PRIMARY KEY ("id")
);

CREATE TABLE "users"
(
    "id"         uuid      NOT NULL DEFAULT gen_random_uuid(),
    "username"   text      NOT NULL,
    "password"   text      NOT NULL,
    "email"      text      NOT NULL,
    "role"       int8      NOT NULL,
    "type"       int8      NOT NULL,
    "last_login" timestamp NOT NULL,
    "created_at" timestamp NOT NULL DEFAULT now(),
    CONSTRAINT "users_pk" PRIMARY KEY ("id")
);

CREATE TABLE "deployments"
(
    "id"          uuid              NOT NULL DEFAULT gen_random_uuid(),
    "user_id"     uuid              NOT NULL,
    "template_id" uuid              NOT NULL,
    "vmid"        integer           NOT NULL,
    "name"        text              NOT NULL,
    "successful"  bool              NOT NULL,
    "completed"   bool              NOT NULL,
    "status"      deployment_status NOT NULL,
    "network"     text              NOT NULL,
    "created_at"  timestamp         NOT NULL DEFAULT NOW(),
    CONSTRAINT "deployments_pk" PRIMARY KEY ("id"),
    CONSTRAINT "deployments_vmid_unique" UNIQUE ("vmid")
);

CREATE TABLE "tasks"
(
    "id"            uuid      NOT NULL DEFAULT gen_random_uuid(),
    "deployment_id" uuid      NOT NULL,
    "user_id"       uuid      NOT NULL,
    "upid"          text      NOT NULL,
    "vmid"          integer   NOT NULL,
    "type"          text      NOT NULL,
    "stage"         text      NOT NULL,
    "progress"      integer   NOT NULL DEFAULT -1,
    "start_time"    timestamp NOT NULL DEFAULT now(),
    CONSTRAINT "tasks_pk" PRIMARY KEY ("id"),
    CONSTRAINT "tasks_unique_upid" UNIQUE ("upid")
);

CREATE TABLE "events"
(
    "id"        int8 GENERATED ALWAYS AS IDENTITY NOT NULL,
    "timestamp" timestamp                         NOT NULL DEFAULT now(),
    "type"      int2                              NOT NULL,
    "user_id"   uuid                              NOT NULL,
    "message"   text                              NOT NULL,
    CONSTRAINT "events_pk" PRIMARY KEY ("id")
);
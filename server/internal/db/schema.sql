CREATE TYPE "deployment_status" AS ENUM (
	'unknown',
	'deploying',
	'running',
	'deleting',
	'starting',
	'failed',
	'stopping'
);

CREATE TYPE "task_type" AS ENUM (
	'unknown',
	'deploy',
	'destroy'
);

CREATE TYPE "config_type" AS ENUM (
	'integer',
	'float',
	'boolean',
	'string'
);

CREATE TABLE "templates" (
	"id" int8 GENERATED ALWAYS AS IDENTITY NOT NULL,
	"enabled" boolean NOT NULL,
	"vmid" integer NOT NULL,
	"name" text NOT NULL,
	"description" text NOT NULL,
	"software" text[] NOT NULL,
	"icon" text NOT NULL,
	"color" text NOT NULL,
	"iface" text NOT NULL,
	"username" text NOT NULL,
	"password" text NOT NULL,
	"created_at" timestamp DEFAULT now() NOT NULL,
	"created_by" int8 NOT NULL,
	CONSTRAINT "templates_pk" PRIMARY KEY ("id")
);

CREATE TABLE "users" (
	"id" int8 GENERATED ALWAYS AS IDENTITY NOT NULL,
	"username" text NOT NULL,
	"password" text NOT NULL,
	"email" text NOT NULL,
	"role" int8 NOT NULL,
	"type" int8 NOT NULL,
	"last_login" timestamp NOT NULL,
	"created_at" timestamp DEFAULT now() NOT NULL,
	CONSTRAINT "users_pk" PRIMARY KEY ("id")
);

CREATE TABLE "deployments" (
	"id" int8 GENERATED ALWAYS AS IDENTITY NOT NULL,
	"user_id" int8 NOT NULL,
	"template_id" int8 NOT NULL,
	"vmid" integer NOT NULL,
	"successful" bool NOT NULL,
	"completed" bool NOT NULL,
	"status" deployment_status NOT NULL,
	"created_at" timestamp DEFAULT NOW() NOT NULL,
	CONSTRAINT "deployments_pk" PRIMARY KEY ("id"),
	CONSTRAINT "deployments_vmid_unique" UNIQUE ("vmid")
);

CREATE TABLE "tasks" (
	"id" int8 GENERATED ALWAYS AS IDENTITY NOT NULL,
	"deployment_id" int8 NOT NULL,
	"upid" text NOT NULL,
	"vmid" integer NOT NULL,
	"type" task_type NOT NULL,
	"start_time" timestamp DEFAULT now() NOT NULL,
	CONSTRAINT "tasks_pk" PRIMARY KEY ("id"),
	CONSTRAINT "tasks_unique_upid" UNIQUE ("upid")
);

CREATE TABLE "config" (
	"key" text NOT NULL,
	"type" config_type NOT NULL,
	"value" text NULL,
	CONSTRAINT "config_pk" PRIMARY KEY ("key")
);

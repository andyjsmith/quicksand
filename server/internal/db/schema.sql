CREATE TYPE "deployment_status" AS ENUM (
	'unknown',
	'deploying',
	'running',
	'deleting',
	'starting',
	'failed',
	'stopping'
);

CREATE TYPE "config_type" AS ENUM (
	'integer',
	'float',
	'boolean',
	'string'
);

CREATE TABLE "templates" (
	"id" uuid DEFAULT gen_random_uuid() NOT NULL,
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
	"created_by" uuid NOT NULL,
	CONSTRAINT "templates_pk" PRIMARY KEY ("id")
);

CREATE TABLE "users" (
	"id" uuid DEFAULT gen_random_uuid() NOT NULL,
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
	"id" uuid DEFAULT gen_random_uuid() NOT NULL,
	"user_id" uuid NOT NULL,
	"template_id" uuid NOT NULL,
	"vmid" integer NOT NULL,
	"successful" bool NOT NULL,
	"completed" bool NOT NULL,
	"status" deployment_status NOT NULL,
	"network" text NOT NULL,
	"created_at" timestamp DEFAULT NOW() NOT NULL,
	CONSTRAINT "deployments_pk" PRIMARY KEY ("id"),
	CONSTRAINT "deployments_vmid_unique" UNIQUE ("vmid")
);

CREATE TABLE "tasks" (
	"id" uuid DEFAULT gen_random_uuid() NOT NULL,
	"deployment_id" uuid NOT NULL,
	"upid" text NOT NULL,
	"vmid" integer NOT NULL,
	"type" text NOT NULL,
	"stage" text NOT NULL,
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

CREATE TABLE "events" (
	"id" int8 GENERATED ALWAYS AS IDENTITY NOT NULL,
	"timestamp" timestamp DEFAULT now() NOT NULL,
	"type" int2 NOT NULL,
	"user_id" uuid NOT NULL,
	"message" text NOT NULL,
	CONSTRAINT "events_pk" PRIMARY KEY ("id")
);

CREATE TABLE "networks" (
	"id" uuid DEFAULT gen_random_uuid() NOT NULL,
	"name" text NOT NULL,
	"bridge" text NOT NULL,
	"created_at" timestamp DEFAULT now() NOT NULL,
	CONSTRAINT "networks_pk" PRIMARY KEY ("id")
)
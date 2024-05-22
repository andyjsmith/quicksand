CREATE TABLE "templates" (
	"id" int8 GENERATED ALWAYS AS IDENTITY NOT NULL,
	"vmid" int8 NOT NULL,
	"name" text NOT NULL,
	"description" text NOT NULL,
	"software" text NOT NULL,
	"icon" text NOT NULL,
	"color" text NOT NULL,
	"iface" text NULL,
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
	"vmid" int8 NOT NULL,
	"task_id" text NOT NULL,
	"successful" bool NOT NULL,
	"completed" bool NOT NULL,
	"created_at" timestamp DEFAULT NOW() NOT NULL,
	CONSTRAINT "deployments_pk" PRIMARY KEY ("id"),
	CONSTRAINT "deployments_vmid_unique" UNIQUE ("vmid")
);


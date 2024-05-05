CREATE TABLE deployments (
	"id" int8 GENERATED ALWAYS AS IDENTITY NOT NULL,
	"user_id" int8 NOT NULL,
	"template_id" int8 NOT NULL,
	"vmid" int8 NOT NULL,
	"created_at" timestamp DEFAULT NOW() NOT NULL,
	CONSTRAINT "deployments_pk" PRIMARY KEY ("id"),
	CONSTRAINT "deployments_vmid_unique" UNIQUE ("vmid")
);
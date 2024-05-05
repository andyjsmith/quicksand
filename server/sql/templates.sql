CREATE TABLE "templates" (
	"id" int8 GENERATED ALWAYS AS IDENTITY NOT NULL,
	"vmid" int8 NOT NULL,
	"name" text NOT NULL,
	"description" text NOT NULL,
	"software" text NOT NULL,
	"icon" text NOT NULL,
	"color" text NOT NULL,
	"created_at" timestamp DEFAULT now() NOT NULL,
	"created_by" int8 NOT NULL,
	CONSTRAINT "templates_pk" PRIMARY KEY ("id")
);
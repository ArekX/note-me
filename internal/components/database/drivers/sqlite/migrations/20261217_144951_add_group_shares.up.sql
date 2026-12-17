CREATE TABLE IF NOT EXISTS "group_share_user" (
    "id" integer primary key autoincrement,
    "group_id" integer not null references "group" ("id"),
    "user_id" integer not null references "user" ("id"),
    "created_at" int8 not null
);

CREATE UNIQUE INDEX IF NOT EXISTS "group_share_user_group_user_index"
    ON "group_share_user" ("group_id", "user_id");

CREATE TABLE IF NOT EXISTS "group_share_link" (
    "id" integer primary key autoincrement,
    "identifier" varchar(255) not null unique,
    "group_id" integer not null references "group" ("id"),
    "created_at" int8 not null,
    "expires_at" int8
);

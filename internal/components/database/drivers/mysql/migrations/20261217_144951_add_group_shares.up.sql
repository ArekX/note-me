CREATE TABLE IF NOT EXISTS "group_share_user" (
    "id" bigint auto_increment primary key,
    "group_id" bigint not null,
    "user_id" bigint not null,
    "created_at" int8 not null,
    unique key "group_share_user_group_user_index" ("group_id", "user_id"),
    foreign key ("group_id") references "group" ("id"),
    foreign key ("user_id") references "user" ("id")
) default charset = utf8mb4 collate = utf8mb4_bin;

CREATE TABLE IF NOT EXISTS "group_share_link" (
    "id" bigint auto_increment primary key,
    "identifier" varchar(255) not null unique,
    "group_id" bigint not null,
    "created_at" int8 not null,
    "expires_at" int8,
    foreign key ("group_id") references "group" ("id")
) default charset = utf8mb4 collate = utf8mb4_bin;

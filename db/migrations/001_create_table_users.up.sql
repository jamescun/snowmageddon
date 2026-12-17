CREATE TABLE users (
  id  UUID  PRIMARY KEY DEFAULT uuidv7(),

  guild_id   TEXT  NOT NULL,
  user_id    TEXT  NOT NULL,
  user_name  TEXT  NOT NULL,

  balls     INTEGER  NOT NULL,
  capacity  INTEGER  NOT NULL,
  factor    INTEGER  NOT NULL,
  hit       INTEGER  NOT NULL,
  hits      INTEGER  NOT NULL,
  coins     INTEGER  NOT NULL,

  created_at  TIMESTAMPTZ  NOT NULL DEFAULT (now() at time zone 'UTC'),
  updated_at  TIMESTAMPTZ  NOT NULL DEFAULT (now() at time zone 'UTC'),
  collect_at  TIMESTAMPTZ,
  deleted_at  TIMESTAMPTZ
);

-- ensure user is uniquely scoped to guild.
CREATE UNIQUE INDEX users_guild_user_id_idx
  ON users(guild_id, user_id);

-- create index for guild leaderboards.
CREATE INDEX users_guild_id_idx
  ON users(guild_id);

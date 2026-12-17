# Snowmaggedon

<img width="270" src="docs/images/snowmageddon.png">

Snowmaggeddon is a Discord bot built by The Wandering Teacup as a fun winter game to playfully throw snowballs at each other.

> [!NOTE]
> This bot is under active development, and as such may change at any given point unexpectedly.


## Deployment

### Database

This bot depends on PostgreSQL, which must have a database, credentials and have the database schema applied.

These migrations may be applied manually, or using [golang-migrate](https://github.com/golang-migrate/migrate).

If using the latter, you may use the `just migrate <hostname>` script, the database credentials must either be in your local `.pgpass` file or have the `PGUSER` and `PGPASSWORD` environment variables set.


### Application

The bot is configured using a single JSON-formatted file, see the example configuration file in [config.example.json](config.example.json) and the definition in [api/v1/config/config](api/v1/config/config.go).

The binary can be created with `just build` script, producing a binary in `dist/snowmageddon`. There is also a [Dockerfile](Dockerfile) available.

Run directly with

```sh
./dist/snowmageddon <path to config.json>
```

or inside a container with

```sh
docker run -v path/to/config.json:/config.json:ro james/snowmageddon:latest /config.json
```

### Compose

Additionally a [compose.yml](compose.yml) file is provided to bring up both the bot and PostgreSQL database together.

At minimum, you will need to set `POSTGRES_PASSWORD` value set to a secure value in your environment `config/` or `.env` file. See an example in [compose.env.example](compose.env.example).

```sh
docker compose up
```

Enjoy!

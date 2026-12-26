package db

import (
	"context"
	"errors"
	"fmt"

	"go.jamescun.com/snowmageddon/db/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgres struct {
	pool *pgxpool.Pool
}

// New established a new pooled [DB] connection backed by PostgreSQL.
func New(ctx context.Context, url string) (DB, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("could not dial postgresql: %w", err)
	}

	return &postgres{pool: pool}, nil
}

func (p *postgres) Close() error {
	p.pool.Close()
	return nil
}

func (p *postgres) CreateUser(ctx context.Context, user *models.User) error {
	const query = `
		INSERT INTO users (guild_id, user_id, user_name, balls, capacity,
			factor, cooldown, modifier, hit, hits, misses, coins)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (guild_id, user_id) DO SELECT
		RETURNING id, guild_id, user_id, user_name, balls, capacity, factor,
			cooldown, modifier, hit, hits, misses, coins, created_at,
			updated_at, collect_at, deleted_at
	`

	err := p.pool.QueryRow(
		ctx, query,
		user.GuildID, user.UserID, user.UserName, user.Balls, user.Capacity,
		user.Factor, user.Cooldown, user.Modifier, user.Hit, user.Hits,
		user.Misses, user.Coins,
	).Scan(
		&user.ID, &user.GuildID, &user.UserID, &user.UserName, &user.Balls,
		&user.Capacity, &user.Factor, &user.Cooldown, &user.Modifier, &user.Hit,
		&user.Hits, &user.Misses, &user.Coins, &user.CreatedAt, &user.UpdatedAt,
		&user.CollectAt, &user.DeletedAt,
	)
	if err != nil {
		return fmt.Errorf("could not create User: %w", err)
	}

	return nil
}

func (p *postgres) UpdateUser(ctx context.Context, user *models.User) error {
	const query = `
		UPDATE users
		SET user_name = $1, balls = $2, capacity = $3, factor = $4, cooldown = $5,
			modifier = $6, hit = $7, hits = $8, misses = $9, coins = $10,
			updated_at = now(),
			collect_at = $11
		WHERE id = $12
		RETURNING updated_at
	`

	err := p.pool.QueryRow(
		ctx, query,
		user.UserName, user.Balls, user.Capacity, user.Factor, user.Cooldown,
		user.Modifier, user.Hit, user.Hits, user.Misses, user.Coins,
		user.CollectAt, user.ID,
	).Scan(&user.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUserNotFound
	} else if err != nil {
		return fmt.Errorf("could not update User: %w", err)
	}

	return nil
}

func (p *postgres) ListMostHit(ctx context.Context, guildID string, limit int) ([]models.User, error) {
	const query = `
		SELECT id, guild_id, user_id, user_name, balls, capacity, factor,
			cooldown, modifier, hit, hits, misses, coins, created_at,
			updated_at, collect_at, deleted_at
		FROM users
		WHERE guild_id = $1
		ORDER BY hit DESC LIMIT $2
	`

	rows, err := p.pool.Query(ctx, query, guildID, limit)
	if err != nil {
		return nil, fmt.Errorf("could not query hits: %w", err)
	}

	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.User])
	if err != nil {
		return nil, fmt.Errorf("could not scan User: %w", err)
	}

	return users, nil
}

func (p *postgres) ListMostHits(ctx context.Context, guildID string, limit int) ([]models.User, error) {
	const query = `
		SELECT id, guild_id, user_id, user_name, balls, capacity, factor,
			cooldown, modifier, hit, hits, misses, coins, created_at,
			updated_at, collect_at, deleted_at
		FROM users
		WHERE guild_id = $1
		ORDER BY hits DESC LIMIT $2
	`

	rows, err := p.pool.Query(ctx, query, guildID, limit)
	if err != nil {
		return nil, fmt.Errorf("could not query hits: %w", err)
	}

	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.User])
	if err != nil {
		return nil, fmt.Errorf("could not scan User: %w", err)
	}

	return users, nil
}

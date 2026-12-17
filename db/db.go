// Package db contains the wrapper around the queries for PostgreSQL.
package db

import (
	"context"
	"errors"

	"go.jamescun.com/snowmageddon/db/models"
)

// ErrUserNotFound is returned when attempting to get a user by Discord
// user, but it does not exist.
var ErrUserNotFound = errors.New("user not found")

// DB is the interface implemented to store user information in the database.
type DB interface {
	// Close the database pool connections, waiting for any in-flight query to
	// complete.
	Close() error

	// CreateUser creates a [models.User] in the database unique to the Discord
	// guild and user id, returning it if it already exists.
	//
	// The [models.User.CreatedAt] and [modules.User.UpdatedAt] fields will be
	// set relative to database server time.
	CreateUser(ctx context.Context, user *models.User) error

	// UpdateUser updates the given [models.User] fields that are configurable,
	// or [ErrUserNotFound] if it does not exist.
	//
	// The [models.User.UpdatedAt] field will be set relative to database
	// server time.
	UpdateUser(ctx context.Context, user *models.User) error

	// ListMostHit returns a list of the [models.User] who have received the
	// most hits in descending order within a guild.
	ListMostHit(ctx context.Context, guildID string, limit int) ([]models.User, error)

	// ListMostHits returns a list of the [models.User] who have successfully
	// thrown the most hits in descending order within a guild.
	ListMostHits(ctx context.Context, guildID string, limit int) ([]models.User, error)
}

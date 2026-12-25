package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrUserNotFound = errors.New("user not found")

type User struct {
	UserID       int64
	Username     string
	PasswordHash string
}

func (store *Store) FindUserByUsername(ctx context.Context, username string) (User, error) {
	query := `
		SELECT
		  users.user_id,
		  users.username,
		  users.password_hash
		FROM users
		WHERE users.username = ?;`

	var user User
	err := store.database.QueryRowContext(ctx, query, username).Scan(
		&user.UserID,
		&user.Username,
		&user.PasswordHash,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find user by username: %w", err)
	}

	return user, nil
}

func (store *Store) CreateUser(ctx context.Context, username string, passwordHash string) error {
	query := `
		INSERT INTO users (
		  username,
		  password_hash
		)
		VALUES (
		  ?,
		  ?
		);`

	_, err := store.database.ExecContext(ctx, query, username, passwordHash)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

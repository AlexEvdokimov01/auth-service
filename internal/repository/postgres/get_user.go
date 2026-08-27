package postgresrepo

import (
	"context"
	"errors"
	"fmt"

	"github.com/AlexEvdokimov01/auth-service/internal/domain"
	coreerrors "github.com/AlexEvdokimov01/auth-service/internal/errors"
	"github.com/jackc/pgx/v5"
)

func (r *UsersRepository) Get(
	ctx context.Context,
	username string,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT id, username, password_hash
	FROM users
	WHERE username = $1;
	`

	row := r.pool.QueryRow(ctx, query, username)

	var userModel UserModel

	err := row.Scan(
		&userModel.ID,
		&userModel.Username,
		&userModel.PasswordHash,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, fmt.Errorf(
				"user with username='%s': %w",
				username,
				coreerrors.ErrUserNotFound,
			)
		}

		return domain.User{}, fmt.Errorf("scan error: %w", err)
	}

	userDomain := domain.NewUser(
		userModel.ID,
		userModel.Username,
		userModel.PasswordHash,
	)

	return userDomain, nil
}

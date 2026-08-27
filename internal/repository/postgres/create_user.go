package postgresrepo

import (
	"context"
	"errors"
	"fmt"

	"github.com/AlexEvdokimov01/auth-service/internal/domain"
	cerrors "github.com/AlexEvdokimov01/auth-service/internal/errors"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *UsersRepository) Create(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	INSERT INTO users (username, password_hash)
	VALUES ($1, $2)
	RETURNING id, username, password_hash;
	`

	row := r.pool.QueryRow(ctx, query, user.Username, user.PasswordHash)

	var userModel UserModel
	err := row.Scan(
		&userModel.ID,
		&userModel.Username,
		&userModel.PasswordHash,
	)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" &&
				pgErr.ConstraintName == "users_username_key" {
				return domain.User{}, cerrors.ErrUsernameAlreadyExists
			}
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

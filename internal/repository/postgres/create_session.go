package postgresrepo

import (
	"context"
	"fmt"

	"github.com/AlexEvdokimov01/auth-service/internal/domain"
)

func (r *SessionsRepository) Create(
	ctx context.Context,
	session domain.Session,
) (domain.Session, error) {

	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		INSERT INTO sessions (
			user_id,
			token_hash,
			expires_at
		)
		VALUES ($1, $2, $3)
		RETURNING
			id,
			user_id,
			token_hash,
			expires_at,
			created_at,
			updated_at;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		session.UserID,
		session.TokenHash,
		session.ExpiresAt,
	)

	var sessionModel SessionModel

	err := row.Scan(
		&sessionModel.ID,
		&sessionModel.UserID,
		&sessionModel.TokenHash,
		&sessionModel.ExpiresAt,
		&sessionModel.CreatedAt,
		&sessionModel.UpdatedAt,
	)
	if err != nil {
		return domain.Session{}, fmt.Errorf("scan error: %w", err)
	}

	return domain.NewSession(
		sessionModel.ID,
		sessionModel.UserID,
		sessionModel.TokenHash,
		sessionModel.ExpiresAt,
		sessionModel.CreatedAt,
		sessionModel.UpdatedAt,
	), nil
}

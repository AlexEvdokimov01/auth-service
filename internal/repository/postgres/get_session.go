package postgresrepo

import (
	"context"
	"errors"
	"fmt"

	"github.com/AlexEvdokimov01/auth-service/internal/domain"
	coreerrors "github.com/AlexEvdokimov01/auth-service/internal/errors"
	"github.com/jackc/pgx/v5"
)

func (r *SessionsRepository) GetByTokenHash(
	ctx context.Context,
	tokenHash string,
) (domain.Session, error) {

	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT
			id,
			user_id,
			token_hash,
			expires_at,
			created_at,
			updated_at
		FROM sessions
		WHERE token_hash = $1;
	`

	row := r.pool.QueryRow(ctx, query, tokenHash)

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
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Session{}, fmt.Errorf(
				"session with token hash not found: %w",
				coreerrors.ErrSessionNotFound,
			)
		}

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

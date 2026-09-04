package postgresrepo

import (
	"context"
	"fmt"
)

func (r *SessionsRepository) Delete(
	ctx context.Context,
	tokenHash string,
) error {

	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		DELETE FROM sessions
		WHERE token_hash = $1;
	`

	_, err := r.pool.Exec(ctx, query, tokenHash)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

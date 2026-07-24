package postgres

import (
	"context"
	"database/sql"
	"goakm/internal/domain"
)

type RefreshTokenRepository struct {
	db *sql.DB
}

func NewRefreshTokenRepository(db *sql.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Save(ctx context.Context, rt *domain.RefreshToken) error {
	query := `INSERT INTO refresh_tokens (user_id, token, expires_at, revoked) VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, query, rt.UserID, rt.Token, rt.ExpiresAt, rt.Revoked)
	return err
}

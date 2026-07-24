package postgres

import (
	"context"
	"database/sql"
	"fmt"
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

func (r *RefreshTokenRepository) FindRT(ctx context.Context, id int) (string, error) {
	query := `SELECT token FROM refresh_tokens WHERE user_id = $1`
	var token string
	err := r.db.QueryRowContext(ctx, query, id).Scan(&token)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (r *RefreshTokenRepository) FindRTByToken(ctx context.Context, token string) (*domain.RefreshToken, error) {
	query := `SELECT id, user_id, token, expires_at, revoked, created_at FROM refresh_tokens WHERE token = $1`

	var data domain.RefreshToken
	err := r.db.QueryRowContext(ctx, query, token).
		Scan(&data.ID, &data.UserID, &data.Token, &data.ExpiresAt, &data.Revoked, &data.CreatedAt)
	if err != nil {
		return nil, err
	}
	fmt.Println(data)
	return &data, nil
}

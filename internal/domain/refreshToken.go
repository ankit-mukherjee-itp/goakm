package domain

import (
	"errors"
	"time"
)

type RefreshToken struct {
	ID        int
	UserID    int
	Token     string
	ExpiresAt time.Time
	Revoked   bool
	CreatedAt time.Time
}

func NewRefreshToken(userID int, token string, expiresAt time.Time) (*RefreshToken, error) {
	if userID == 0 {
		return nil, errors.New("userID is required")
	}
	if token == "" {
		return nil, errors.New("token is required")
	}
	return &RefreshToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
		Revoked:   false,
	}, nil
}

func (rt *RefreshToken) IsExpired() bool {
	return time.Now().After(rt.ExpiresAt)
}

func (rt *RefreshToken) IsValid() bool {
	return !rt.Revoked && !rt.IsExpired()
}

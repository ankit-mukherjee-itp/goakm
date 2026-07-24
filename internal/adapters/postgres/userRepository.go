package postgres

import (
	"context"
	"database/sql"
	"goakm/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Save(ctx context.Context, user *domain.User) error {
	query := `INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id`
	return r.db.QueryRowContext(ctx, query, user.Name, user.Email).Scan(&user.Id)
}
func (r *UserRepository) FindById(ctx context.Context, id int) (*domain.User, error) {
	query := `SELECT id, name, email FROM users WHERE id = $1`
	var u domain.User
	err := r.db.QueryRowContext(ctx, query, id).Scan(&u.Id, &u.Email, &u.Name)

	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) FindUser(ctx context.Context, name string, email string) (*domain.User, error) {
	query := `SELECT id, name, email FROM users WHERE name = $1 AND email = $2`
	var u domain.User
	err := r.db.QueryRowContext(ctx, query, name, email).Scan(&u.Id, &u.Name, &u.Email)

	if err != nil {
		return nil, err
	}
	return &u, nil
}

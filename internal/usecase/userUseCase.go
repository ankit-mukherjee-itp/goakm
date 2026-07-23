package usecase

import (
	"context"
	"fmt"
	"goakm/internal/domain"
)

type UserRepository interface {
	Save(ctx context.Context, user *domain.User) error
	FindById(ctx context.Context, id int) (*domain.User, error)
}

type UserUseCase struct {
	repo UserRepository
}

func NewUserUseCase(repo UserRepository) *UserUseCase {
	return &UserUseCase{repo: repo}
}

func (uc *UserUseCase) CreateUser(ctx context.Context, name string, email string) (*domain.User, error) {
	user := domain.NewUser(name, email)
	err := uc.repo.Save(ctx, user)

	if err != nil {
		return nil, err
	}
	return user, nil
}

func (uc *UserUseCase) GetUser(ctx context.Context, id int) (*domain.User, error) {
	fmt.Println(id)
	user, err := uc.repo.FindById(ctx, id)
	fmt.Println(user)
	if err != nil {
		return nil, err
	}
	return user, nil
}

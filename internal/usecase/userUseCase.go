package usecase

import (
	"context"
	"fmt"
	"goakm/internal/adapters/jwtx"
	"goakm/internal/domain"
	"time"
)

type UserRepository interface {
	Save(ctx context.Context, user *domain.User) error
	FindById(ctx context.Context, id int) (*domain.User, error)
	// FindUser(ctx context.Context, name string, email string) (string, error)
}

type RefreshTokenRepository interface {
	Save(ctx context.Context, rt *domain.RefreshToken) error
}

type UserUseCase struct {
	repo UserRepository
	rT   RefreshTokenRepository
}

func NewUserUseCase(repo UserRepository, rT RefreshTokenRepository) *UserUseCase {
	return &UserUseCase{repo: repo, rT: rT}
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

func (uc *UserUseCase) CreateNewUser(ctx context.Context, name string, email string) (*domain.User, jwtx.TokenPair, error) {
	user := domain.NewUser(name, email)
	err := uc.repo.Save(ctx, user)
	if err != nil {
		return nil, jwtx.TokenPair{}, err
	}
	tokenPair, err2 := jwtx.GenerateTokenPair(user.Id)
	if err2 != nil {
		return nil, jwtx.TokenPair{}, err2
	}
	refreshToken, err3 := domain.NewRefreshToken(user.Id, tokenPair.RefreshToken, time.Now().Add(7*24*time.Hour))

	if err3 != nil {
		return nil, jwtx.TokenPair{}, err3
	}

	err4 := uc.rT.Save(ctx, refreshToken)

	if err4 != nil {
		return nil, jwtx.TokenPair{}, err4
	}
	return user, tokenPair, nil
}

// func (uc *UserUseCase) GetNewUser(ctx context.Context, name string, email string) (*domain.User, error) {
// 	user, err := uc.repo.FindUser(ctx, name, email)
// 	if err != nil {
// 		return nil, err
// 	}
// 	return user, nil
// }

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
	FindUser(ctx context.Context, name string, email string) (*domain.User, error)
}

type RefreshTokenRepository interface {
	Save(ctx context.Context, rt *domain.RefreshToken) error
	FindRT(ctx context.Context, id int) (string, error)
	FindRTByToken(ctx context.Context, token string) (*domain.RefreshToken, error)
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

func (uc *UserUseCase) GetNewUser(ctx context.Context, name string, email string) (*domain.User, jwtx.TokenPair, string, error) {
	user, err := uc.repo.FindUser(ctx, name, email)
	if err != nil {
		return nil, jwtx.TokenPair{}, "", err
	}
	userRefreshToken, err2 := uc.rT.FindRT(ctx, user.Id)
	if err2 != nil {
		return nil, jwtx.TokenPair{}, "Not Authenticated", err2
	}
	accessToken, err3 := jwtx.GenerateAccessToken(user.Id)

	if err3 != nil {
		return nil, jwtx.TokenPair{}, "", err2
	}

	tokenPair := jwtx.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: userRefreshToken,
	}

	return user, tokenPair, "Authenticated", nil
}

func (uc *UserUseCase) GetRefreshToken(ctx context.Context, refreshToken string) (*domain.RefreshToken, error) {
	rtoken, err := uc.rT.FindRTByToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}
	return rtoken, nil
}

func (uc *UserUseCase) GetAccessToken(ctx context.Context, user_id int) (string, error) {
	accessToken, err2 := jwtx.GenerateAccessToken(user_id)
	if err2 != nil {
		return "", err2
	}
	return accessToken, nil
}

package service

import (
	"context"
	"fmt"
	"time"

	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/model"
	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/repository"
	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Login(ctx context.Context, userId, password string) (string, error)
	Registered(ctx context.Context, newUser *model.User) (string, error)
	UpdateUserDetails(ctx context.Context, id string, u *model.User) (*model.User, error)
	DeleteUser(ctx context.Context, id string) error
}

type authService struct {
	repo         repository.AuthRepository
	jwtSecretKey string
}

// Registered implements [AuthService].
func (a *authService) Registered(ctx context.Context, newUser *model.User) (string, error) {

	hassedPassword, err := bcrypt.GenerateFromPassword([]byte(newUser.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", nil
	}
	user := &model.User{
		UserId:   newUser.UserId,
		Password: string(hassedPassword),
		Role:     newUser.Role,
		Address:  newUser.Address,
		IsActive: true,
	}

	res, err := a.repo.CreateUser(ctx, user)

	if err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"userId": res.UserId,
		"role":   res.Role,
		"exp":    time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	singedToken, err := token.SignedString([]byte(a.jwtSecretKey))
	if err != nil {
		return "", err
	}

	return singedToken, nil
}

func (a *authService) Login(ctx context.Context, userId string, password string) (string, error) {
	res, err := a.repo.GetByUserId(ctx, userId)
	if err != nil {
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(res.Password), []byte(password)); err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"userId": res.UserId,
		"role":   res.Role,
		"exp":    time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	singedToken, err := token.SignedString([]byte(a.jwtSecretKey))
	if err != nil {
		return "", err
	}

	return singedToken, nil

}

func (a *authService) UpdateUserDetails(ctx context.Context, id string, u *model.User) (*model.User, error) {

	if u.Role == "admin" {
		return nil, fmt.Errorf("admin role cannot be updated, contact admin")
	}
	res, err := a.repo.UpdateUserDetails(ctx, id, u)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (a *authService) DeleteUser(ctx context.Context, id string) error {

	err := a.repo.DeleteUser(ctx, id)
	if err != nil {
		return err
	}
	return nil
}

func NewAuthService(repo repository.AuthRepository, secrect string) AuthService {
	return &authService{
		repo:         repo,
		jwtSecretKey: secrect,
	}
}

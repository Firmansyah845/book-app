package user

import (
	"time"

	"github.com/Firmansyah845/book-app/internal/config"
	"github.com/Firmansyah845/book-app/pkg/helper"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service interface {
	Register(req RegisterRequest) (*AuthResponse, *helper.AppError)
	Login(req LoginRequest) (*AuthResponse, *helper.AppError)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Register(req RegisterRequest) (*AuthResponse, *helper.AppError) {
	existing, _ := s.repo.FindByEmail(req.Email)
	if existing != nil {
		return nil, helper.ErrConflict("email already registered")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, helper.ErrInternal("failed to hash password")
	}

	u := &User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashed),
	}

	if err := s.repo.Create(u); err != nil {
		return nil, helper.ErrInternal("failed to create user")
	}

	token, err := s.generateToken(u)
	if err != nil {
		return nil, helper.ErrInternal("failed to generate token")
	}

	return &AuthResponse{
		Token: token,
		User:  toUserResponse(u),
	}, nil
}

func (s *service) Login(req LoginRequest) (*AuthResponse, *helper.AppError) {
	u, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, helper.ErrUnauthorized("invalid email or password")
		}
		return nil, helper.ErrInternal("failed to find user")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		return nil, helper.ErrUnauthorized("invalid email or password")
	}

	token, tokenErr := s.generateToken(u)
	if tokenErr != nil {
		return nil, helper.ErrInternal("failed to generate token")
	}

	return &AuthResponse{
		Token: token,
		User:  toUserResponse(u),
	}, nil
}

func (s *service) generateToken(u *User) (string, error) {
	claims := jwt.MapClaims{
		"sub":   u.ID.String(),
		"email": u.Email,
		"name":  u.Name,
		"exp":   time.Now().Add(config.JWT.Expiry * time.Hour).Unix(),
		"iat":   time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.JWT.Secret))
}

func toUserResponse(u *User) UserResponse {
	return UserResponse{
		ID:    u.ID.String(),
		Name:  u.Name,
		Email: u.Email,
	}
}

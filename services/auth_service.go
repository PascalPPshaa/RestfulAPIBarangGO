package services

import (
	"RestfulAPIBarang/dto"
	"RestfulAPIBarang/middleware"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Login(req dto.LoginRequest) (string, error)
}

type authService struct{}

func NewAuthService() AuthService {
	return &authService{}
}

func (s *authService) Login(req dto.LoginRequest) (string, error) {
	// Hardcoded admin credentials
	if req.Username != "admin" || req.Password != "admin123" {
		return "", bcrypt.ErrMismatchedHashAndPassword
	}

	// Generate JWT token
	token, err := middleware.GenerateToken(req.Username)
	if err != nil {
		return "", err
	}

	return token, nil
}

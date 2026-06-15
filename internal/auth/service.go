package auth

import (
	"context"
	"errors"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type LoginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	User        User   `json:"user"`
}

type Service struct {
	adminEmail    string
	adminPassword string
	jwt           *JWTService
}

func NewService(adminEmail, adminPassword string, jwt *JWTService) *Service {
	return &Service{
		adminEmail:    adminEmail,
		adminPassword: adminPassword,
		jwt:           jwt,
	}
}

func (s *Service) Login(_ context.Context, req LoginRequest) (LoginResponse, error) {
	if req.Email != s.adminEmail || req.Password != s.adminPassword {
		return LoginResponse{}, errors.New("invalid credentials")
	}

	user := User{
		ID:    "admin",
		Email: s.adminEmail,
		Role:  "admin",
	}

	token, err := s.jwt.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return LoginResponse{}, err
	}

	return LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int(s.jwt.ttl.Seconds()),
		User:        user,
	}, nil
}

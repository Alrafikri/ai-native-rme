package service

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/anomalyco/ai-native-rme/internal/middleware"
	"github.com/anomalyco/ai-native-rme/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	store     *repository.Store
	jwtSecret string
	jwtExpiry time.Duration
}

func NewAuthService(store *repository.Store, jwtSecret string, jwtExpiry time.Duration) *AuthService {
	return &AuthService{
		store:     store,
		jwtSecret: jwtSecret,
		jwtExpiry: jwtExpiry,
	}
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token    string `json:"token"`
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	ClinicID string `json:"clinic_id"`
	StaffID  string `json:"staff_id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

func (s *AuthService) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	user, err := s.store.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	staff, err := s.store.GetStaffByUserID(ctx, repository.GetStaffByUserIDParams{
		UserID:   user.ID,
		TenantID: user.TenantID,
	})
	if err != nil {
		return nil, errors.New("user not associated with any clinic")
	}

	now := time.Now()
	claims := &middleware.Claims{
		UserID:   user.ID.String(),
		TenantID: user.TenantID.String(),
		ClinicID: staff.ClinicID.String(),
		StaffID:  staff.ID.String(),
		Email:    user.Email,
		Role:     staff.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "ai-native-rme",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token:    tokenStr,
		UserID:   user.ID.String(),
		TenantID: user.TenantID.String(),
		ClinicID: staff.ClinicID.String(),
		StaffID:  staff.ID.String(),
		Name:     user.Name,
		Email:    user.Email,
		Role:     staff.Role,
	}, nil
}

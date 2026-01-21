package service

import (
	"context"
	"time"

	"bookhub/internal/model"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	users      UserRepository
	jwtSecret  []byte
	jwtExpires time.Duration
}

func NewAuthService(users UserRepository, jwtSecret string, expiresMin int) *AuthService {
	return &AuthService{
		users:      users,
		jwtSecret:  []byte(jwtSecret),
		jwtExpires: time.Duration(expiresMin) * time.Minute,
	}
}

func (s *AuthService) Register(ctx context.Context, username, email, password string) (string, model.User, error) {
	details := []FieldError{}
	if len(username) < 3 {
		details = append(details, FieldError{Field: "username", Issue: "must be at least 3 characters"})
	}
	email = normalizeEmail(email)
	if !validateEmail(email) {
		details = append(details, FieldError{Field: "email", Issue: "invalid email"})
	}
	if !validatePassword(password) {
		details = append(details, FieldError{Field: "password", Issue: "must be at least 8 characters"})
	}
	if len(details) > 0 {
		return "", model.User{}, ValidationError(details)
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", model.User{}, InternalError()
	}

	user := model.User{
		ID:           uuid.NewString(),
		Username:     username,
		Email:        email,
		PasswordHash: string(hashed),
		Role:         "user",
	}

	created, err := s.users.Create(ctx, user)
	if err != nil {
		if isUniqueViolation(err) {
			return "", model.User{}, ConflictError("username or email already exists")
		}
		return "", model.User{}, InternalError()
	}

	token, err := s.issueToken(created)
	if err != nil {
		return "", model.User{}, InternalError()
	}
	created.PasswordHash = ""
	return token, created, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, model.User, error) {
	email = normalizeEmail(email)
	if !validateEmail(email) {
		return "", model.User{}, ValidationError([]FieldError{{Field: "email", Issue: "invalid email"}})
	}

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil || user == nil {
		return "", model.User{}, UnauthorizedError()
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", model.User{}, UnauthorizedError()
	}

	token, err := s.issueToken(*user)
	if err != nil {
		return "", model.User{}, InternalError()
	}
	user.PasswordHash = ""
	return token, *user, nil
}

func (s *AuthService) Profile(ctx context.Context, userID string) (model.User, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil || user == nil {
		return model.User{}, NotFoundError("user not found")
	}
	user.PasswordHash = ""
	return *user, nil
}

func (s *AuthService) issueToken(user model.User) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   user.ID,
		ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtExpires)),
		IssuedAt:  jwt.NewNumericDate(now),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  claims.Subject,
		"exp":  claims.ExpiresAt.Unix(),
		"iat":  claims.IssuedAt.Unix(),
		"role": user.Role,
	})
	return token.SignedString(s.jwtSecret)
}

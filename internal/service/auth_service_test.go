package service

import (
	"context"
	"testing"

	"bookhub/internal/model"
)

type fakeUserRepo struct {
	users map[string]model.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: map[string]model.User{}}
}

func (f *fakeUserRepo) Create(ctx context.Context, user model.User) (model.User, error) {
	f.users[user.Email] = user
	return user, nil
}

func (f *fakeUserRepo) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	if u, ok := f.users[email]; ok {
		return &u, nil
	}
	return nil, nil
}

func (f *fakeUserRepo) FindByID(ctx context.Context, id string) (*model.User, error) {
	for _, u := range f.users {
		if u.ID == id {
			return &u, nil
		}
	}
	return nil, nil
}

func TestAuthRegisterValidation(t *testing.T) {
	repo := newFakeUserRepo()
	svc := NewAuthService(repo, "secret", 60)

	_, _, err := svc.Register(context.Background(), "ab", "bad", "123")
	if err == nil {
		t.Fatalf("expected validation error")
	}
	appErr, ok := err.(*AppError)
	if !ok || appErr.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestAuthRegisterAndLogin(t *testing.T) {
	repo := newFakeUserRepo()
	svc := NewAuthService(repo, "secret", 60)

	token, user, err := svc.Register(context.Background(), "alice", "alice@example.com", "password1")
	if err != nil {
		t.Fatalf("register error: %v", err)
	}
	if token == "" || user.ID == "" {
		t.Fatalf("expected token and user id")
	}

	token, user, err = svc.Login(context.Background(), "alice@example.com", "password1")
	if err != nil {
		t.Fatalf("login error: %v", err)
	}
	if token == "" || user.ID == "" {
		t.Fatalf("expected token and user id")
	}
}

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/edamasop/auth/auth"
	"github.com/edamasop/auth/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

type fakeUsers struct {
	users map[string]*model.User
	next  int64
}

func (f *fakeUsers) Create(_ context.Context, user *model.User) error {
	if _, exists := f.users[user.Email]; exists {
		return errors.New("duplicate key value violates unique constraint")
	}
	f.next++
	user.ID = f.next
	f.users[user.Email] = user
	return nil
}

func (f *fakeUsers) GetByEmail(_ context.Context, email string) (*model.User, error) {
	if user, ok := f.users[email]; ok {
		return user, nil
	}
	return nil, pgx.ErrNoRows
}

func (f *fakeUsers) GetByID(_ context.Context, id int64) (*model.User, error) {
	for _, user := range f.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, pgx.ErrNoRows
}

func (f *fakeUsers) Count(context.Context) (int64, error) { return int64(len(f.users)), nil }

func TestAuthService(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		password  string
		wantErrIs error
		wantToken bool
	}{
		{name: "register", email: "user@example.com", password: "password123", wantToken: true},
		{name: "invalid email", email: "not-an-email", password: "password123", wantErrIs: ErrInvalidArgument},
		{name: "short password", email: "user2@example.com", password: "short", wantErrIs: ErrInvalidArgument},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUsers{users: make(map[string]*model.User)}
			service := NewAuth(auth.NewManager("test-secret", time.Hour), repo, logrus.NewEntry(logrus.New()))

			result, err := service.Register(context.Background(), tt.email, tt.password)

			if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
				t.Fatalf("expected %v, got %v", tt.wantErrIs, err)
			}
			if tt.wantToken && (err != nil || result == nil || result.Token == "") {
				t.Fatalf("expected token, got result=%#v err=%v", result, err)
			}
		})
	}
}

func TestLogin(t *testing.T) {
	repo := &fakeUsers{users: make(map[string]*model.User)}
	service := NewAuth(auth.NewManager("test-secret", time.Hour), repo, logrus.NewEntry(logrus.New()))

	if _, err := service.Register(context.Background(), "user@example.com", "password123"); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		email    string
		password string
		wantErr  bool
	}{
		{name: "valid credentials", email: "user@example.com", password: "password123"},
		{name: "wrong password", email: "user@example.com", password: "wrong-password", wantErr: true},
		{name: "unknown user", email: "missing@example.com", password: "password123", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.Login(context.Background(), tt.email, tt.password)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error mismatch: %v", err)
			}
		})
	}
}

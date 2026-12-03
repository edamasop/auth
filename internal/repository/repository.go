package repository

import (
	"context"
	"github.com/edamasop/auth/internal/model"
	"github.com/edamasop/auth/internal/repository/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User interface {
	Create(ctx context.Context, user *model.User) error
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByID(ctx context.Context, id int64) (*model.User, error)
	Count(ctx context.Context) (int64, error)
}

type Repositories struct {
	User User
}

func New(db *pgxpool.Pool) *Repositories {
	return &Repositories{User: postgres.NewUserRepository(db)}
}

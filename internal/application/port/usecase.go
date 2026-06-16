package port

import (
	"context"

	"user-management/internal/domain"
)

// UserUsecase is the input port — implemented by the application service.
type UserUsecase interface {
	Register(ctx context.Context, name, email, password string) (*domain.User, error)
	RegisterBulk(ctx context.Context, inputs []domain.UserInput) ([]*domain.User, error)
	Login(ctx context.Context, email, password string) (string, error)
	GetUser(ctx context.Context, id string) (*domain.User, error)
	ListUsers(ctx context.Context) ([]domain.User, error)
	UpdateUser(ctx context.Context, id, name, email string) error
	DeleteUser(ctx context.Context, id string) error
}

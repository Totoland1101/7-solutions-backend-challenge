package port

import (
	"context"

	"user-management/internal/domain"
)

// UserRepository is the output port — implemented by the MongoDB adapter.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	CreateMany(ctx context.Context, users []*domain.User) error
	FindByID(ctx context.Context, id string) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindAll(ctx context.Context) ([]domain.User, error)
	Update(ctx context.Context, id, name, email string) error
	Delete(ctx context.Context, id string) error
	Count(ctx context.Context) (int64, error)
}

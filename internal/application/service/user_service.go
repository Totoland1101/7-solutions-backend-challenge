package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"

	"user-management/internal/application/port"
	"user-management/internal/domain"
	pkgjwt "user-management/pkg/jwt"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

type userService struct {
	repo      port.UserRepository
	jwtSecret string
	jwtExpiry time.Duration
}

func NewUserService(repo port.UserRepository, jwtSecret string, jwtExpiry time.Duration) port.UserUsecase {
	return &userService{repo: repo, jwtSecret: jwtSecret, jwtExpiry: jwtExpiry}
}

func (s *userService) Register(ctx context.Context, name, email, password string) (*domain.User, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}
	if !emailRegex.MatchString(email) {
		return nil, errors.New("invalid email format")
	}
	if len(password) < 6 {
		return nil, errors.New("password must be at least 6 characters")
	}

	existing, _ := s.repo.FindByEmail(ctx, email)
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		ID:        primitive.NewObjectID(),
		Name:      name,
		Email:     email,
		Password:  string(hashed),
		CreatedAt: time.Now().UTC(),
	}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) RegisterBulk(ctx context.Context, inputs []domain.UserInput) ([]*domain.User, error) {
	if len(inputs) == 0 {
		return nil, errors.New("input array must not be empty")
	}

	users := make([]*domain.User, 0, len(inputs))
	for i, inp := range inputs {
		if inp.Name == "" {
			return nil, fmt.Errorf("item %d: name is required", i)
		}
		if !emailRegex.MatchString(inp.Email) {
			return nil, fmt.Errorf("item %d: invalid email format", i)
		}
		if len(inp.Password) < 6 {
			return nil, fmt.Errorf("item %d: password must be at least 6 characters", i)
		}
		existing, _ := s.repo.FindByEmail(ctx, inp.Email)
		if existing != nil {
			return nil, fmt.Errorf("item %d: email already registered", i)
		}
		hashed, err := bcrypt.GenerateFromPassword([]byte(inp.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		users = append(users, &domain.User{
			ID:        primitive.NewObjectID(),
			Name:      inp.Name,
			Email:     inp.Email,
			Password:  string(hashed),
			CreatedAt: time.Now().UTC(),
		})
	}

	if err := s.repo.CreateMany(ctx, users); err != nil {
		return nil, err
	}
	return users, nil
}

func (s *userService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil || user == nil {
		return "", errors.New("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}
	return pkgjwt.Generate(user.ID.Hex(), s.jwtSecret, s.jwtExpiry)
}

func (s *userService) GetUser(ctx context.Context, id string) (*domain.User, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *userService) ListUsers(ctx context.Context) ([]domain.User, error) {
	return s.repo.FindAll(ctx)
}

func (s *userService) UpdateUser(ctx context.Context, id, name, email string) error {
	if name == "" && email == "" {
		return errors.New("at least one field (name or email) is required")
	}
	if email != "" && !emailRegex.MatchString(email) {
		return errors.New("invalid email format")
	}
	return s.repo.Update(ctx, id, name, email)
}

func (s *userService) DeleteUser(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

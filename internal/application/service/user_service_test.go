package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"user-management/internal/application/service"
	"user-management/internal/domain"
)

// mockRepo implements port.UserRepository in-memory.
type mockRepo struct {
	users   map[string]*domain.User
	byEmail map[string]*domain.User
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		users:   make(map[string]*domain.User),
		byEmail: make(map[string]*domain.User),
	}
}

func (m *mockRepo) Create(_ context.Context, user *domain.User) error {
	if _, exists := m.byEmail[user.Email]; exists {
		return errors.New("duplicate email")
	}
	m.users[user.ID.Hex()] = user
	m.byEmail[user.Email] = user
	return nil
}

func (m *mockRepo) FindByID(_ context.Context, id string) (*domain.User, error) {
	if u, ok := m.users[id]; ok {
		return u, nil
	}
	return nil, errors.New("user not found")
}

func (m *mockRepo) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	return m.byEmail[email], nil
}

func (m *mockRepo) FindAll(_ context.Context) ([]domain.User, error) {
	users := make([]domain.User, 0, len(m.users))
	for _, u := range m.users {
		users = append(users, *u)
	}
	return users, nil
}

func (m *mockRepo) Update(_ context.Context, id, name, email string) error {
	u, ok := m.users[id]
	if !ok {
		return errors.New("user not found")
	}
	if name != "" {
		u.Name = name
	}
	if email != "" {
		delete(m.byEmail, u.Email)
		u.Email = email
		m.byEmail[email] = u
	}
	return nil
}

func (m *mockRepo) Delete(_ context.Context, id string) error {
	u, ok := m.users[id]
	if !ok {
		return errors.New("user not found")
	}
	delete(m.byEmail, u.Email)
	delete(m.users, id)
	return nil
}

func (m *mockRepo) CreateMany(_ context.Context, users []*domain.User) error {
	for _, u := range users {
		if _, exists := m.byEmail[u.Email]; exists {
			return errors.New("duplicate email")
		}
		m.users[u.ID.Hex()] = u
		m.byEmail[u.Email] = u
	}
	return nil
}

func (m *mockRepo) Count(_ context.Context) (int64, error) {
	return int64(len(m.users)), nil
}

// --- Tests ---

func TestRegister(t *testing.T) {
	svc := service.NewUserService(newMockRepo(), "secret", time.Hour)

	t.Run("success", func(t *testing.T) {
		user, err := svc.Register(context.Background(), "Alice", "alice@example.com", "password123")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if user.Name != "Alice" {
			t.Errorf("name: want Alice, got %s", user.Name)
		}
		if user.Password == "password123" {
			t.Error("password must be hashed")
		}
	})

	t.Run("duplicate email", func(t *testing.T) {
		svc2 := service.NewUserService(newMockRepo(), "secret", time.Hour)
		svc2.Register(context.Background(), "Alice", "alice@example.com", "password123") //nolint
		_, err := svc2.Register(context.Background(), "Alice2", "alice@example.com", "password123")
		if err == nil {
			t.Fatal("expected error for duplicate email")
		}
	})

	t.Run("invalid email", func(t *testing.T) {
		_, err := svc.Register(context.Background(), "Bob", "not-an-email", "password123")
		if err == nil {
			t.Fatal("expected error for invalid email")
		}
	})

	t.Run("short password", func(t *testing.T) {
		_, err := svc.Register(context.Background(), "Bob", "bob@example.com", "123")
		if err == nil {
			t.Fatal("expected error for short password")
		}
	})

	t.Run("empty name", func(t *testing.T) {
		_, err := svc.Register(context.Background(), "", "carol@example.com", "password123")
		if err == nil {
			t.Fatal("expected error for empty name")
		}
	})
}

func TestLogin(t *testing.T) {
	svc := service.NewUserService(newMockRepo(), "secret", time.Hour)
	_, err := svc.Register(context.Background(), "Alice", "alice@example.com", "password123")
	if err != nil {
		t.Fatalf("test setup failed: %v", err)
	}

	t.Run("success", func(t *testing.T) {
		token, err := svc.Login(context.Background(), "alice@example.com", "password123")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if token == "" {
			t.Error("expected non-empty token")
		}
	})

	t.Run("wrong password", func(t *testing.T) {
		_, err := svc.Login(context.Background(), "alice@example.com", "wrongpass")
		if err == nil {
			t.Fatal("expected error for wrong password")
		}
	})

	t.Run("unknown email", func(t *testing.T) {
		_, err := svc.Login(context.Background(), "unknown@example.com", "password123")
		if err == nil {
			t.Fatal("expected error for unknown email")
		}
	})
}

func TestGetUser(t *testing.T) {
	svc := service.NewUserService(newMockRepo(), "secret", time.Hour)
	user, err := svc.Register(context.Background(), "Alice", "alice@example.com", "password123")
	if err != nil {
		t.Fatalf("test setup failed: %v", err)
	}

	t.Run("success", func(t *testing.T) {
		found, err := svc.GetUser(context.Background(), user.ID.Hex())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if found.Email != "alice@example.com" {
			t.Errorf("email: want alice@example.com, got %s", found.Email)
		}
	})

	t.Run("not found", func(t *testing.T) {
		_, err := svc.GetUser(context.Background(), primitive.NewObjectID().Hex())
		if err == nil {
			t.Fatal("expected error for non-existent user")
		}
	})
}

func TestListUsers(t *testing.T) {
	svc := service.NewUserService(newMockRepo(), "secret", time.Hour)
	svc.Register(context.Background(), "Alice", "alice@example.com", "password123") //nolint
	svc.Register(context.Background(), "Bob", "bob@example.com", "password123")     //nolint

	users, err := svc.ListUsers(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(users) != 2 {
		t.Errorf("expected 2 users, got %d", len(users))
	}
}

func TestUpdateUser(t *testing.T) {
	svc := service.NewUserService(newMockRepo(), "secret", time.Hour)
	user, err := svc.Register(context.Background(), "Alice", "alice@example.com", "password123")
	if err != nil {
		t.Fatalf("test setup failed: %v", err)
	}

	t.Run("update name", func(t *testing.T) {
		if err := svc.UpdateUser(context.Background(), user.ID.Hex(), "Alice Updated", ""); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("update email", func(t *testing.T) {
		if err := svc.UpdateUser(context.Background(), user.ID.Hex(), "", "alice-new@example.com"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("invalid email", func(t *testing.T) {
		if err := svc.UpdateUser(context.Background(), user.ID.Hex(), "", "bad-email"); err == nil {
			t.Fatal("expected error for invalid email")
		}
	})

	t.Run("no fields", func(t *testing.T) {
		if err := svc.UpdateUser(context.Background(), user.ID.Hex(), "", ""); err == nil {
			t.Fatal("expected error when no fields provided")
		}
	})
}

func TestDeleteUser(t *testing.T) {
	svc := service.NewUserService(newMockRepo(), "secret", time.Hour)
	user, err := svc.Register(context.Background(), "Alice", "alice@example.com", "password123")
	if err != nil {
		t.Fatalf("test setup failed: %v", err)
	}

	t.Run("success", func(t *testing.T) {
		if err := svc.DeleteUser(context.Background(), user.ID.Hex()); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("already deleted", func(t *testing.T) {
		if err := svc.DeleteUser(context.Background(), user.ID.Hex()); err == nil {
			t.Fatal("expected error for already deleted user")
		}
	})
}

func TestRegisterBulk(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := service.NewUserService(newMockRepo(), "secret", time.Hour)
		users, err := svc.RegisterBulk(context.Background(), []domain.UserInput{
			{Name: "Alice", Email: "alice@example.com", Password: "password123"},
			{Name: "Bob", Email: "bob@example.com", Password: "password456"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(users) != 2 {
			t.Errorf("expected 2 users, got %d", len(users))
		}
	})

	t.Run("empty input", func(t *testing.T) {
		svc := service.NewUserService(newMockRepo(), "secret", time.Hour)
		_, err := svc.RegisterBulk(context.Background(), []domain.UserInput{})
		if err == nil {
			t.Fatal("expected error for empty input")
		}
	})

	t.Run("invalid email in array", func(t *testing.T) {
		svc := service.NewUserService(newMockRepo(), "secret", time.Hour)
		_, err := svc.RegisterBulk(context.Background(), []domain.UserInput{
			{Name: "Alice", Email: "not-an-email", Password: "password123"},
		})
		if err == nil {
			t.Fatal("expected error for invalid email")
		}
	})

	t.Run("duplicate email in array", func(t *testing.T) {
		svc := service.NewUserService(newMockRepo(), "secret", time.Hour)
		svc.Register(context.Background(), "Alice", "alice@example.com", "password123") //nolint
		_, err := svc.RegisterBulk(context.Background(), []domain.UserInput{
			{Name: "Alice2", Email: "alice@example.com", Password: "password456"},
		})
		if err == nil {
			t.Fatal("expected error for duplicate email")
		}
	})

	t.Run("short password in array", func(t *testing.T) {
		svc := service.NewUserService(newMockRepo(), "secret", time.Hour)
		_, err := svc.RegisterBulk(context.Background(), []domain.UserInput{
			{Name: "Alice", Email: "alice@example.com", Password: "123"},
		})
		if err == nil {
			t.Fatal("expected error for short password")
		}
	})
}

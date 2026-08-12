package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/repository"
	"klinik-antrian-api/internal/service"
)

type mockUserRepo struct {
	createFn     func(ctx context.Context, u *model.User) error
	getByEmailFn func(ctx context.Context, email string) (*model.User, error)
	getByIDFn    func(ctx context.Context, id uuid.UUID) (*model.User, error)
}

func (m *mockUserRepo) Create(ctx context.Context, u *model.User) error {
	return m.createFn(ctx, u)
}
func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	return m.getByEmailFn(ctx, email)
}
func (m *mockUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	return m.getByIDFn(ctx, id)
}

func TestAuthService_Register(t *testing.T) {
	t.Run("sukses", func(t *testing.T) {
		var saved *model.User
		repo := &mockUserRepo{
			createFn: func(ctx context.Context, u *model.User) error {
				u.ID = uuid.New()
				u.CreatedAt = time.Now()
				u.UpdatedAt = time.Now()
				saved = u
				return nil
			},
		}
		svc := service.NewAuthService(repo, "secret", time.Hour)

		u, err := svc.Register(context.Background(), service.RegisterInput{
			Nama: "Budi", Email: "Budi@Example.com", Password: "password123",
		})

		require.NoError(t, err)
		assert.Equal(t, "budi@example.com", u.Email, "email harus dinormalisasi ke lowercase")
		assert.Equal(t, model.RolePasien, u.Role, "registrasi publik hanya boleh membuat role pasien")
		require.NotNil(t, saved)
		assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(saved.PasswordHash), []byte("password123")))
	})

	t.Run("password terlalu pendek", func(t *testing.T) {
		repo := &mockUserRepo{}
		svc := service.NewAuthService(repo, "secret", time.Hour)

		_, err := svc.Register(context.Background(), service.RegisterInput{
			Nama: "Budi", Email: "budi@example.com", Password: "short",
		})

		require.ErrorIs(t, err, service.ErrValidation)
	})

	t.Run("email sudah terdaftar", func(t *testing.T) {
		repo := &mockUserRepo{
			createFn: func(ctx context.Context, u *model.User) error {
				return repository.ErrDuplicate
			},
		}
		svc := service.NewAuthService(repo, "secret", time.Hour)

		_, err := svc.Register(context.Background(), service.RegisterInput{
			Nama: "Budi", Email: "budi@example.com", Password: "password123",
		})

		require.ErrorIs(t, err, service.ErrEmailTaken)
	})
}

func TestAuthService_Login(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	require.NoError(t, err)
	existing := &model.User{ID: uuid.New(), Email: "budi@example.com", PasswordHash: string(hash), Role: model.RolePasien}

	t.Run("sukses mengembalikan token valid", func(t *testing.T) {
		repo := &mockUserRepo{
			getByEmailFn: func(ctx context.Context, email string) (*model.User, error) {
				require.Equal(t, "budi@example.com", email)
				return existing, nil
			},
		}
		svc := service.NewAuthService(repo, "secret", time.Hour)

		token, u, err := svc.Login(context.Background(), "Budi@Example.com", "password123")

		require.NoError(t, err)
		assert.NotEmpty(t, token)
		assert.Equal(t, existing.ID, u.ID)

		claims, err := service.ParseToken(token, "secret")
		require.NoError(t, err)
		assert.Equal(t, existing.ID, claims.UserID)
		assert.Equal(t, model.RolePasien, claims.Role)
	})

	t.Run("password salah", func(t *testing.T) {
		repo := &mockUserRepo{
			getByEmailFn: func(ctx context.Context, email string) (*model.User, error) { return existing, nil },
		}
		svc := service.NewAuthService(repo, "secret", time.Hour)

		_, _, err := svc.Login(context.Background(), "budi@example.com", "salah")

		require.ErrorIs(t, err, service.ErrInvalidCredentials)
	})

	t.Run("email tidak ditemukan", func(t *testing.T) {
		repo := &mockUserRepo{
			getByEmailFn: func(ctx context.Context, email string) (*model.User, error) { return nil, repository.ErrNotFound },
		}
		svc := service.NewAuthService(repo, "secret", time.Hour)

		_, _, err := svc.Login(context.Background(), "tidakada@example.com", "password123")

		require.ErrorIs(t, err, service.ErrInvalidCredentials)
	})
}

func TestParseToken_TokenSalahDitolak(t *testing.T) {
	_, err := service.ParseToken("bukan.token.valid", "secret")
	require.Error(t, err)
}

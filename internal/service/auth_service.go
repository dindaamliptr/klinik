package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/repository"
)

// UserRepository adalah kontrak minimum yang dibutuhkan AuthService, sehingga mudah di-mock pada unit test.
type UserRepository interface {
	Create(ctx context.Context, u *model.User) error
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByID(ctx context.Context, id int64) (*model.User, error)
}

// SessionInvalidator adalah kontrak minimum yang dibutuhkan AuthService untuk membuat semua
// token milik satu user langsung tidak berlaku lagi (dipakai saat logout).
type SessionInvalidator interface {
	InvalidateSessions(ctx context.Context, userID int64) error
}

type AuthService struct {
	users     UserRepository
	sessions  SessionInvalidator
	jwtSecret string
	jwtExpiry time.Duration
}

func NewAuthService(users UserRepository, sessions SessionInvalidator, jwtSecret string, jwtExpiry time.Duration) *AuthService {
	return &AuthService{users: users, sessions: sessions, jwtSecret: jwtSecret, jwtExpiry: jwtExpiry}
}

type RegisterInput struct {
	Nama      string
	Email     string
	Password  string
	NoTelepon string
}

// Register mendaftarkan akun pasien baru. Role admin hanya dibuat melalui seed migration,
// bukan lewat endpoint publik, untuk mencegah eskalasi hak akses oleh pengguna umum.
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*model.User, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Nama = strings.TrimSpace(in.Nama)

	if in.Nama == "" {
		return nil, fmt.Errorf("%w: nama wajib diisi", ErrValidation)
	}
	if !strings.Contains(in.Email, "@") {
		return nil, fmt.Errorf("%w: format email tidak valid", ErrValidation)
	}
	if len(in.Password) < 8 {
		return nil, fmt.Errorf("%w: password minimal 8 karakter", ErrValidation)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	u := &model.User{
		Nama:         in.Nama,
		Email:        in.Email,
		PasswordHash: string(hash),
		Role:         model.RolePasien,
		NoTelepon:    in.NoTelepon,
	}
	if err := s.users.Create(ctx, u); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, ErrEmailTaken
		}
		return nil, err
	}
	return u, nil
}

// Login memverifikasi kredensial dan mengembalikan JWT access token.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, *model.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := s.users.GetByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		return "", nil, ErrInvalidCredentials
	}
	if err != nil {
		return "", nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	token, err := s.generateToken(u)
	if err != nil {
		return "", nil, err
	}
	return token, u, nil
}

func (s *AuthService) generateToken(u *model.User) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":   strconv.FormatInt(u.ID, 10),
		"email": u.Email,
		"role":  string(u.Role),
		"iat":   now.Unix(),
		"exp":   now.Add(s.jwtExpiry).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

// Claims merepresentasikan payload token yang telah diverifikasi.
type Claims struct {
	UserID   int64
	Email    string
	Role     model.Role
	IssuedAt time.Time
}

// ParseToken memverifikasi signature & masa berlaku token, lalu mengekstrak claims.
func ParseToken(tokenString, secret string) (*Claims, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("token tidak valid: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("token tidak valid")
	}

	sub, _ := claims["sub"].(string)
	userID, err := strconv.ParseInt(sub, 10, 64)
	if err != nil {
		return nil, errors.New("token tidak valid: sub bukan id yang valid")
	}
	email, _ := claims["email"].(string)
	role, _ := claims["role"].(string)
	iat, _ := claims["iat"].(float64)

	return &Claims{UserID: userID, Email: email, Role: model.Role(role), IssuedAt: time.Unix(int64(iat), 0)}, nil
}

// Logout memverifikasi email+password (sama seperti Login) DAN memastikan token yang sedang
// dipakai (callerID, dari middleware Auth) benar-benar milik akun yang sama -- jadi tidak
// cukup cuma tahu password orang lain, harus sedang login sebagai akun itu juga. Setelah
// lolos, SEMUA token JWT milik akun itu langsung tidak berlaku lagi, bukan cuma yang sedang
// dipakai. Berlaku sama untuk admin maupun pasien, tidak dibedakan lewat kode.
func (s *AuthService) Logout(ctx context.Context, callerID int64, email, password string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := s.users.GetByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrInvalidCredentials
	}
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return ErrInvalidCredentials
	}
	if u.ID != callerID {
		return fmt.Errorf("%w: token yang dipakai bukan milik akun ini", ErrForbidden)
	}
	return s.sessions.InvalidateSessions(ctx, u.ID)
}

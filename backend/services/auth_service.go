package services

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"backend/models"
	"backend/repositories"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidInput       = errors.New("data input tidak valid")
	ErrEmailAlreadyExists = errors.New("email sudah terdaftar")
	ErrInvalidCredentials = errors.New("email atau password salah")
)

type AuthService struct {
	UserRepository *repositories.UserRepository
}

func NewAuthService(userRepository *repositories.UserRepository) *AuthService {
	return &AuthService{
		UserRepository: userRepository,
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	request models.RegisterRequest,
) (*models.User, error) {

	name := strings.TrimSpace(request.Name)
	email := strings.ToLower(strings.TrimSpace(request.Email))
	password := request.Password

	if name == "" {
		return nil, fmt.Errorf("%w: nama wajib diisi", ErrInvalidInput)
	}

	if len(name) > 100 {
		return nil, fmt.Errorf("%w: nama maksimal 100 karakter", ErrInvalidInput)
	}

	if email == "" {
		return nil, fmt.Errorf("%w: email wajib diisi", ErrInvalidInput)
	}

	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email {
		return nil, fmt.Errorf("%w: format email tidak valid", ErrInvalidInput)
	}

	if len(email) > 150 {
		return nil, fmt.Errorf("%w: email maksimal 150 karakter", ErrInvalidInput)
	}

	if len(password) < 8 {
		return nil, fmt.Errorf("%w: password minimal 8 karakter", ErrInvalidInput)
	}

	// Hash password sebelum disimpan ke database.
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal mengenkripsi password: %w", err)
	}

	user := &models.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
	}

	err = s.UserRepository.Create(ctx, user)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrEmailAlreadyExists
		}

		return nil, fmt.Errorf("gagal registrasi user: %w", err)
	}

	// Jangan mengirim hash password ke handler.
	user.Password = ""

	return user, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	request models.LoginRequest,
) (*models.User, error) {

	email := strings.ToLower(strings.TrimSpace(request.Email))
	password := request.Password

	if email == "" || password == "" {
		return nil, fmt.Errorf("%w: email dan password wajib diisi", ErrInvalidInput)
	}

	user, err := s.UserRepository.FindByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Jangan mengirim hash password ke handler.
	user.Password = ""

	return user, nil
}

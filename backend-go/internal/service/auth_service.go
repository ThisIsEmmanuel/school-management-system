package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/repository"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

const (
	tokenLifetime     = 8 * time.Hour
	minPasswordOnAdd  = 6
	minPasswordOnEdit = 8
)

type AuthService struct {
	users     *repository.UserRepository
	jwtSecret string
}

func NewAuthService(users *repository.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{users: users, jwtSecret: jwtSecret}
}

// LoginResult is what the browser receives after a successful login.
type LoginResult struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*LoginResult, error) {
	user, err := s.users.GetByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		if errors.Is(err, utils.ErrNotFound) {
			return nil, utils.Unauthorized("invalid email or password")
		}
		return nil, fmt.Errorf("auth service login: %w", err)
	}

	if err := utils.ComparePassword(user.PasswordHash, password); err != nil {
		return nil, utils.Unauthorized("invalid email or password")
	}

	token, err := utils.GenerateToken(s.jwtSecret, user.ID, user.Email, user.Role, tokenLifetime)
	if err != nil {
		return nil, fmt.Errorf("auth service create token: %w", err)
	}

	return &LoginResult{Token: token, User: user}, nil
}

// Register creates a new account. Only an administrator can call it.
func (s *AuthService) Register(ctx context.Context, fullName, email, password, role string) (*models.User, error) {
	fullName = strings.TrimSpace(fullName)
	email = strings.TrimSpace(email)

	if fullName == "" || email == "" {
		return nil, utils.BadRequest("full name and email are required")
	}
	if !models.ValidRole(role) {
		return nil, utils.BadRequest("role must be admin, teacher or student")
	}
	if len(password) < minPasswordOnAdd {
		return nil, utils.BadRequest("password must be at least 6 characters")
	}

	// Emails are compared ignoring upper and lower case.
	_, err := s.users.GetByEmail(ctx, email)
	if err == nil {
		return nil, utils.Conflict("email already registered")
	}
	if !errors.Is(err, utils.ErrNotFound) {
		return nil, fmt.Errorf("auth service register lookup: %w", err)
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("auth service hash password: %w", err)
	}

	user, err := s.users.Create(ctx, fullName, email, hash, role)
	if err != nil {
		if errors.Is(err, utils.ErrConflict) {
			return nil, utils.Conflict("email already registered")
		}
		return nil, fmt.Errorf("auth service register: %w", err)
	}
	return user, nil
}

// ChangePassword lets a logged-in user change their own password.
func (s *AuthService) ChangePassword(ctx context.Context, userID int, currentPassword, newPassword string) error {
	if len(newPassword) < minPasswordOnEdit {
		return utils.BadRequest("new password must be at least 8 characters")
	}

	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, utils.ErrNotFound) {
			return utils.NotFound("user not found")
		}
		return fmt.Errorf("auth service change password lookup: %w", err)
	}

	if err := utils.ComparePassword(user.PasswordHash, currentPassword); err != nil {
		return utils.BadRequest("current password is incorrect")
	}

	hash, err := utils.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("auth service hash password: %w", err)
	}

	if err := s.users.UpdatePassword(ctx, userID, hash); err != nil {
		return fmt.Errorf("auth service change password: %w", err)
	}
	return nil
}

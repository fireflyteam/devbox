package auth

import (
	"errors"
	"fmt"

	"devbox/backend/internal/models"
	"devbox/backend/internal/services"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Service handles authentication business logic.
type Service struct {
	db  *gorm.DB
	org *services.OrganizationService
	secret string
}

// NewService creates a new auth service.
func NewService(db *gorm.DB, secret string) *Service {
	return &Service{
		db:     db,
		org:    services.NewOrganizationService(db),
		secret: secret,
	}
}

// RegisterInput is the payload for user registration.
type RegisterInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Name     string `json:"name"`
}

// LoginInput is the payload for user login.
type LoginInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// AuthResponse contains tokens and user info.
type AuthResponse struct {
	AccessToken string      `json:"access_token"`
	User        models.User `json:"user"`
}

// Register creates a new user and returns an access token.
func (s *Service) Register(input RegisterInput) (*AuthResponse, error) {
	var existing models.User
	if err := s.db.Where("email = ?", input.Email).First(&existing).Error; err == nil {
		return nil, errors.New("email already registered")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := models.User{
		Email:    input.Email,
		Password: string(hash),
		Name:     input.Name,
	}
	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}

	// Create a default personal organization for the new user.
	if _, err := s.org.CreatePersonalOrganization(&user); err != nil {
		return nil, fmt.Errorf("failed to create default organization: %w", err)
	}

	token, err := GenerateAccessToken(user.ID, user.Email, s.secret)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{AccessToken: token, User: user}, nil
}

// Login validates credentials and returns an access token.
func (s *Service) Login(input LoginInput) (*AuthResponse, error) {
	var user models.User
	if err := s.db.Where("email = ?", input.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid email or password")
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	token, err := GenerateAccessToken(user.ID, user.Email, s.secret)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{AccessToken: token, User: user}, nil
}

// GetUserByID fetches a user by UUID.
func (s *Service) GetUserByID(id uuid.UUID) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

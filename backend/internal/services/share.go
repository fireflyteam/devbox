package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"devbox/backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ShareService manages public share links.
type ShareService struct {
	db *gorm.DB
}

// NewShareService creates a new share service.
func NewShareService(db *gorm.DB) *ShareService {
	return &ShareService{db: db}
}

// CreateShareLink creates a new share link for an item.
func (s *ShareService) CreateShareLink(itemID, createdBy uuid.UUID, permission string, expiresAt *time.Time) (*models.ShareLink, error) {
	if permission != "read" && permission != "edit" {
		permission = "read"
	}

	token, err := generateToken()
	if err != nil {
		return nil, err
	}

	link := models.ShareLink{
		FileItemID: itemID,
		Token:      token,
		Permission: permission,
		ExpiresAt:  expiresAt,
		CreatedBy:  createdBy,
	}
	if err := s.db.Create(&link).Error; err != nil {
		return nil, err
	}
	return &link, nil
}

// GetShareLinkByToken finds a valid share link by token.
func (s *ShareService) GetShareLinkByToken(token string) (*models.ShareLink, error) {
	var link models.ShareLink
	if err := s.db.Where("token = ?", token).First(&link).Error; err != nil {
		return nil, err
	}
	if link.ExpiresAt != nil && link.ExpiresAt.Before(time.Now()) {
		return nil, errors.New("share link expired")
	}
	return &link, nil
}

// ListShareLinks returns share links for an item.
func (s *ShareService) ListShareLinks(itemID uuid.UUID) ([]models.ShareLink, error) {
	var links []models.ShareLink
	err := s.db.Where("file_item_id = ?", itemID).Find(&links).Error
	return links, err
}

// DeleteShareLink removes a share link.
func (s *ShareService) DeleteShareLink(linkID uuid.UUID) error {
	return s.db.Delete(&models.ShareLink{}, "id = ?", linkID).Error
}

func generateToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

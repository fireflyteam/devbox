package services

import (
	"devbox/backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// WorkspaceService manages workspace operations.
type WorkspaceService struct {
	db *gorm.DB
}

// NewWorkspaceService creates a new workspace service.
func NewWorkspaceService(db *gorm.DB) *WorkspaceService {
	return &WorkspaceService{db: db}
}

// CreateWorkspace creates a workspace inside an organization.
func (s *WorkspaceService) CreateWorkspace(orgID uuid.UUID, name string) (*models.Workspace, error) {
	ws := models.Workspace{
		OrganizationID: orgID,
		Name:           name,
		RootPath:       "/",
	}
	if err := s.db.Create(&ws).Error; err != nil {
		return nil, err
	}
	return &ws, nil
}

// ListWorkspaces returns workspaces for an organization.
func (s *WorkspaceService) ListWorkspaces(orgID uuid.UUID) ([]models.Workspace, error) {
	var workspaces []models.Workspace
	err := s.db.Where("organization_id = ?", orgID).Find(&workspaces).Error
	return workspaces, err
}

// GetWorkspaceByID fetches a workspace by ID.
func (s *WorkspaceService) GetWorkspaceByID(id uuid.UUID) (*models.Workspace, error) {
	var ws models.Workspace
	if err := s.db.First(&ws, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &ws, nil
}

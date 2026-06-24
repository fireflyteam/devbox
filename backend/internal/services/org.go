package services

import (
	"errors"

	"devbox/backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// OrganizationService manages orgs and memberships.
type OrganizationService struct {
	db *gorm.DB
}

// NewOrganizationService creates a new organization service.
func NewOrganizationService(db *gorm.DB) *OrganizationService {
	return &OrganizationService{db: db}
}

// CreatePersonalOrganization creates a default org and workspace for a new user.
func (s *OrganizationService) CreatePersonalOrganization(user *models.User) (*models.Organization, error) {
	slug := "personal-" + user.ID.String()
	org := models.Organization{
		Name:    user.Name + "'s Workspace",
		Slug:    slug,
		OwnerID: user.ID,
	}
	if err := s.db.Create(&org).Error; err != nil {
		return nil, err
	}

	membership := models.Membership{
		UserID:         user.ID,
		OrganizationID: org.ID,
		Role:           "owner",
	}
	if err := s.db.Create(&membership).Error; err != nil {
		return nil, err
	}

	// Create a default workspace for the new organization.
	workspace := models.Workspace{
		OrganizationID: org.ID,
		Name:           "My Files",
		RootPath:       "/",
	}
	if err := s.db.Create(&workspace).Error; err != nil {
		return nil, err
	}

	return &org, nil
}

// GetOrganizationByID fetches an organization.
func (s *OrganizationService) GetOrganizationByID(id uuid.UUID) (*models.Organization, error) {
	var org models.Organization
	if err := s.db.First(&org, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &org, nil
}

// ListUserOrganizations returns orgs the user belongs to.
func (s *OrganizationService) ListUserOrganizations(userID uuid.UUID) ([]models.Organization, error) {
	var orgs []models.Organization
	err := s.db.Joins("JOIN memberships ON memberships.organization_id = organizations.id").
		Where("memberships.user_id = ?", userID).
		Find(&orgs).Error
	return orgs, err
}

// GetUserDefaultOrganization returns the user's first organization.
func (s *OrganizationService) GetUserDefaultOrganization(userID uuid.UUID) (*models.Organization, error) {
	var org models.Organization
	err := s.db.Joins("JOIN memberships ON memberships.organization_id = organizations.id").
		Where("memberships.user_id = ?", userID).
		Order("organizations.created_at ASC").
		First(&org).Error
	if err != nil {
		return nil, err
	}
	return &org, nil
}

var roleWeights = map[string]int{
	"viewer": 1,
	"editor": 2,
	"admin":  3,
	"owner":  4,
}

// GetUserRole returns the user's role in an organization, or empty string if not a member.
func (s *OrganizationService) GetUserRole(userID, orgID uuid.UUID) (string, error) {
	var membership models.Membership
	if err := s.db.Where("user_id = ? AND organization_id = ?", userID, orgID).First(&membership).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	return membership.Role, nil
}

// HasWorkspaceAccess checks if a user is a member of the workspace's organization.
func (s *OrganizationService) HasWorkspaceAccess(userID, workspaceID uuid.UUID) (bool, string, error) {
	var ws models.Workspace
	if err := s.db.First(&ws, "id = ?", workspaceID).Error; err != nil {
		return false, "", err
	}
	role, err := s.GetUserRole(userID, ws.OrganizationID)
	if err != nil {
		return false, "", err
	}
	return role != "", role, nil
}

// RequireRole checks if a user's role meets the minimum required role.
func (s *OrganizationService) RequireRole(userRole, minRole string) bool {
	userWeight, ok := roleWeights[userRole]
	if !ok {
		return false
	}
	minWeight, ok := roleWeights[minRole]
	if !ok {
		return false
	}
	return userWeight >= minWeight
}

// RequireOrgAccess checks if a user has at least the given role in an org.
func (s *OrganizationService) RequireOrgAccess(userID, orgID uuid.UUID, minRole string) bool {
	role, err := s.GetUserRole(userID, orgID)
	if err != nil {
		return false
	}
	return s.RequireRole(role, minRole)
}

// ListMembers returns all memberships for an organization.
func (s *OrganizationService) ListMembers(orgID uuid.UUID) ([]models.Membership, error) {
	var memberships []models.Membership
	err := s.db.Where("organization_id = ?", orgID).Preload("User").Find(&memberships).Error
	return memberships, err
}

// InviteMember adds a user to an organization with the given role.
func (s *OrganizationService) InviteMember(orgID uuid.UUID, user *models.User, role string) (*models.Membership, error) {
	// Check if already a member.
	var existing models.Membership
	if err := s.db.Where("organization_id = ? AND user_id = ?", orgID, user.ID).First(&existing).Error; err == nil {
		existing.Role = role
		if err := s.db.Save(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}

	membership := models.Membership{
		UserID:         user.ID,
		OrganizationID: orgID,
		Role:           role,
	}
	if err := s.db.Create(&membership).Error; err != nil {
		return nil, err
	}
	return &membership, nil
}

// RemoveMember removes a user from an organization.
func (s *OrganizationService) RemoveMember(orgID, userID uuid.UUID) error {
	return s.db.Where("organization_id = ? AND user_id = ?", orgID, userID).Delete(&models.Membership{}).Error
}

// GetUserByEmail finds a user by email.
func (s *OrganizationService) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

package services

import (
	"devbox/backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CommentService manages file comments.
type CommentService struct {
	db *gorm.DB
}

// NewCommentService creates a new comment service.
func NewCommentService(db *gorm.DB) *CommentService {
	return &CommentService{db: db}
}

// CreateCommentInput is the payload for a new comment.
type CreateCommentInput struct {
	FileItemID string
	VersionID  *string
	Content    string
	LineStart  *int
	LineEnd    *int
	AuthorID   uuid.UUID
}

// CreateComment adds a comment to a file.
func (s *CommentService) CreateComment(input CreateCommentInput) (*models.Comment, error) {
	itemID, err := uuid.Parse(input.FileItemID)
	if err != nil {
		return nil, err
	}

	var versionID *uuid.UUID
	if input.VersionID != nil && *input.VersionID != "" {
		vid, err := uuid.Parse(*input.VersionID)
		if err != nil {
			return nil, err
		}
		versionID = &vid
	}

	comment := models.Comment{
		FileItemID: itemID,
		VersionID:  versionID,
		AuthorID:   input.AuthorID,
		Content:    input.Content,
		LineStart:  input.LineStart,
		LineEnd:    input.LineEnd,
		Status:     "open",
	}
	if err := s.db.Create(&comment).Error; err != nil {
		return nil, err
	}

	// Reload with author.
	if err := s.db.Preload("Author").First(&comment, "id = ?", comment.ID).Error; err != nil {
		return nil, err
	}

	return &comment, nil
}

// ListComments returns comments for a file item.
func (s *CommentService) ListComments(fileItemID uuid.UUID) ([]models.Comment, error) {
	var comments []models.Comment
	err := s.db.Where("file_item_id = ?", fileItemID).
		Order("created_at ASC").
		Preload("Author").
		Find(&comments).Error
	return comments, err
}

// UpdateCommentInput is the payload for updating a comment.
type UpdateCommentInput struct {
	Content string
	Status  string
}

// UpdateComment modifies content and/or status.
func (s *CommentService) UpdateComment(commentID, authorID uuid.UUID, input UpdateCommentInput) (*models.Comment, error) {
	var comment models.Comment
	if err := s.db.First(&comment, "id = ?", commentID).Error; err != nil {
		return nil, err
	}
	if comment.AuthorID != authorID {
		return nil, nil // not authorized
	}

	if input.Content != "" {
		comment.Content = input.Content
	}
	if input.Status != "" {
		comment.Status = input.Status
	}

	if err := s.db.Save(&comment).Error; err != nil {
		return nil, err
	}

	if err := s.db.Preload("Author").First(&comment, "id = ?", comment.ID).Error; err != nil {
		return nil, err
	}
	return &comment, nil
}

// DeleteComment removes a comment if the user is the author.
func (s *CommentService) DeleteComment(commentID, authorID uuid.UUID) error {
	var comment models.Comment
	if err := s.db.First(&comment, "id = ?", commentID).Error; err != nil {
		return err
	}
	if comment.AuthorID != authorID {
		return nil // not authorized
	}
	return s.db.Delete(&comment).Error
}

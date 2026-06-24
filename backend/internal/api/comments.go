package api

import (
	"net/http"

	"devbox/backend/internal/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// CreateCommentRequest is the payload for a new comment.
type CreateCommentRequest struct {
	VersionID string `json:"version_id"`
	Content   string `json:"content" validate:"required"`
	LineStart *int   `json:"line_start"`
	LineEnd   *int   `json:"line_end"`
}

// CreateComment adds a comment to a file.
func (s *Server) CreateComment(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
	}

	var req CreateCommentRequest
	if err := c.Bind(&req); err != nil || req.Content == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "content is required"})
	}

	comment, err := s.commentSvc.CreateComment(services.CreateCommentInput{
		FileItemID: itemID.String(),
		VersionID:  nilIfEmpty(req.VersionID),
		Content:    req.Content,
		LineStart:  req.LineStart,
		LineEnd:    req.LineEnd,
		AuthorID:   userID,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	s.broadcastEvent(map[string]interface{}{
		"type":       "comment.created",
		"file_id":    itemID.String(),
		"comment_id": comment.ID.String(),
	})
	s.broadcastToFileRoom(itemID.String(), WebSocketMessage{
		Type: "comment.created",
		Payload: map[string]interface{}{
			"file_id":    itemID.String(),
			"comment_id": comment.ID.String(),
			"comment":    comment,
		},
	})

	return c.JSON(http.StatusCreated, comment)
}

// ListComments returns comments for a file.
func (s *Server) ListComments(c echo.Context) error {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
	}

	comments, err := s.commentSvc.ListComments(itemID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, comments)
}

// UpdateCommentRequest is the payload for updating a comment.
type UpdateCommentRequest struct {
	Content string `json:"content"`
	Status  string `json:"status"`
}

// UpdateComment modifies a comment.
func (s *Server) UpdateComment(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	commentID, err := uuid.Parse(c.Param("comment_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid comment id"})
	}

	var req UpdateCommentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	comment, err := s.commentSvc.UpdateComment(commentID, userID, services.UpdateCommentInput{
		Content: req.Content,
		Status:  req.Status,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if comment == nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
	}

	s.broadcastEvent(map[string]interface{}{
		"type":       "comment.updated",
		"file_id":    comment.FileItemID.String(),
		"comment_id": comment.ID.String(),
	})
	s.broadcastToFileRoom(comment.FileItemID.String(), WebSocketMessage{
		Type: "comment.updated",
		Payload: map[string]interface{}{
			"file_id":    comment.FileItemID.String(),
			"comment_id": comment.ID.String(),
			"comment":    comment,
		},
	})

	return c.JSON(http.StatusOK, comment)
}

// DeleteComment removes a comment.
func (s *Server) DeleteComment(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	commentID, err := uuid.Parse(c.Param("comment_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid comment id"})
	}

	if err := s.commentSvc.DeleteComment(commentID, userID); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	s.broadcastEvent(map[string]interface{}{
		"type":       "comment.deleted",
		"comment_id": commentID.String(),
	})
	s.broadcastToFileRoom("", WebSocketMessage{
		Type: "comment.deleted",
		Payload: map[string]interface{}{
			"comment_id": commentID.String(),
		},
	})

	return c.JSON(http.StatusNoContent, nil)
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

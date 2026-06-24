package api

import (
	"io"
	"net/http"
	"time"

	"devbox/backend/internal/models"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// CreateShareLinkRequest is the payload for creating a share link.
type CreateShareLinkRequest struct {
	Permission string `json:"permission"`
	ExpiresIn  *int   `json:"expires_in"` // hours
}

// CreateShareLink creates a public link for an item.
func (s *Server) CreateShareLink(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
	}

	var req CreateShareLinkRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	permission := req.Permission
	if permission == "" {
		permission = "read"
	}

	var expiresAt *time.Time
	if req.ExpiresIn != nil && *req.ExpiresIn > 0 {
		t := time.Now().Add(time.Duration(*req.ExpiresIn) * time.Hour)
		expiresAt = &t
	}

	link, err := s.shareSvc.CreateShareLink(itemID, userID, permission, expiresAt)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, link)
}

// ListShareLinks returns share links for an item.
func (s *Server) ListShareLinks(c echo.Context) error {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
	}

	links, err := s.shareSvc.ListShareLinks(itemID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, links)
}

// DeleteShareLink removes a share link.
func (s *Server) DeleteShareLink(c echo.Context) error {
	linkID, err := uuid.Parse(c.Param("link_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid link id"})
	}

	if err := s.shareSvc.DeleteShareLink(linkID); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusNoContent, nil)
}

// AccessSharedItem returns metadata for a shared item.
func (s *Server) AccessSharedItem(c echo.Context) error {
	token := c.Param("token")
	if token == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "token required"})
	}

	link, err := s.shareSvc.GetShareLinkByToken(token)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "link not found or expired"})
	}

	item, err := s.fileSvc.GetItemByID(link.FileItemID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "item not found"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"item":       item,
		"permission": link.Permission,
	})
}

// DownloadSharedItem downloads a shared file.
func (s *Server) DownloadSharedItem(c echo.Context) error {
	token := c.Param("token")
	if token == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "token required"})
	}

	link, err := s.shareSvc.GetShareLinkByToken(token)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "link not found or expired"})
	}

	item, err := s.fileSvc.GetItemByID(link.FileItemID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "item not found"})
	}
	if item.Type != models.ItemTypeFile {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "item is not a file"})
	}

	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		err := s.fileSvc.DownloadFile(c.Request().Context(), item.ID, pw)
		if err != nil {
			pw.CloseWithError(err)
		}
	}()

	return c.Stream(http.StatusOK, item.MimeType, pr)
}

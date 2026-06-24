package api

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// MergeRequest initiates or resolves a three-way merge.
type MergeRequest struct {
	BaseVersionID   string  `json:"base_version_id"`
	LocalVersionID  string  `json:"local_version_id"`
	RemoteVersionID string  `json:"remote_version_id"`
	ResolvedContent *string `json:"resolved_content,omitempty"`
}

// MergeResponse returns the result of a merge.
type MergeResponse struct {
	Version      int    `json:"version"`
	HasConflict  bool   `json:"has_conflict"`
	Content      string `json:"content,omitempty"`
	PreviewOnly  bool   `json:"preview_only"`
}

// MergeFileVersions performs a three-way merge of file versions.
func (s *Server) MergeFileVersions(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
	}

	var req MergeRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	baseVersionID, err := uuid.Parse(req.BaseVersionID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid base_version_id"})
	}
	localVersionID, err := uuid.Parse(req.LocalVersionID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid local_version_id"})
	}
	remoteVersionID, err := uuid.Parse(req.RemoteVersionID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid remote_version_id"})
	}

	// Preview mode: return auto-merged content without creating a version.
	if req.ResolvedContent == nil {
		content, err := s.fileSvc.PreviewMerge(c.Request().Context(), itemID, baseVersionID, localVersionID, remoteVersionID)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, MergeResponse{
			PreviewOnly: true,
			HasConflict: true, // preview always shows conflict markers if present
			Content:     content,
		})
	}

	version, err := s.fileSvc.MergeVersions(c.Request().Context(), itemID, baseVersionID, localVersionID, remoteVersionID, req.ResolvedContent, userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	s.broadcastEvent(map[string]interface{}{
		"type":         "file.changed",
		"file_id":      itemID.String(),
		"workspace_id": version.FileItemID,
		"version":      version.Version,
	})

	return c.JSON(http.StatusOK, MergeResponse{
		Version:     version.Version,
		HasConflict: false,
	})
}

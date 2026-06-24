package api

import (
	"bytes"
	"io"
	"net/http"

	"devbox/backend/internal/auth"
	"devbox/backend/internal/models"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// ---------- Auth ----------

func (s *Server) Register(c echo.Context) error {
	var input auth.RegisterInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}
	if input.Email == "" || input.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "email and password are required"})
	}

	resp, err := s.authSvc.Register(input)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, resp)
}

func (s *Server) Login(c echo.Context) error {
	var input auth.LoginInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	resp, err := s.authSvc.Login(input)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, resp)
}

func (s *Server) Me(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	user, err := s.authSvc.GetUserByID(userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, user)
}

// ---------- Organizations ----------

func (s *Server) ListOrganizations(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	orgs, err := s.orgSvc.ListUserOrganizations(userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, orgs)
}

// ---------- Workspaces ----------

type createWorkspaceRequest struct {
	OrganizationID string `json:"organization_id"`
	Name           string `json:"name" validate:"required"`
}

func (s *Server) CreateWorkspace(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	var req createWorkspaceRequest
	if err := c.Bind(&req); err != nil || req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "name is required"})
	}

	orgID := uuid.Nil
	if req.OrganizationID != "" {
		parsed, err := uuid.Parse(req.OrganizationID)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid organization_id"})
		}
		orgID = parsed
	} else {
		org, err := s.orgSvc.GetUserDefaultOrganization(userID)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "no organization found"})
		}
		orgID = org.ID
	}

	if !s.orgSvc.RequireOrgAccess(userID, orgID, "editor") {
		return forbiddenResponse(c)
	}

	ws, err := s.wsSvc.CreateWorkspace(orgID, req.Name)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, ws)
}

func (s *Server) ListWorkspaces(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	orgs, err := s.orgSvc.ListUserOrganizations(userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	var allWorkspaces []models.Workspace
	for _, org := range orgs {
		workspaces, err := s.wsSvc.ListWorkspaces(org.ID)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		allWorkspaces = append(allWorkspaces, workspaces...)
	}

	return c.JSON(http.StatusOK, allWorkspaces)
}

// ---------- Files/Folders ----------

type createFolderRequest struct {
	ParentID *string `json:"parent_id"`
	Name     string  `json:"name" validate:"required"`
}

func (s *Server) CreateFolder(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	wsID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid workspace id"})
	}

	var req createFolderRequest
	if err := c.Bind(&req); err != nil || req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "name is required"})
	}

	var parentID *uuid.UUID
	if req.ParentID != nil && *req.ParentID != "" {
		pid, err := uuid.Parse(*req.ParentID)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid parent_id"})
		}
		parentID = &pid
	}

	folder, err := s.fileSvc.CreateFolder(wsID, parentID, req.Name, userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, folder)
}

func (s *Server) ListItems(c echo.Context) error {
	wsID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid workspace id"})
	}

	parentIDStr := c.QueryParam("parent_id")
	var parentID *uuid.UUID
	if parentIDStr != "" {
		pid, err := uuid.Parse(parentIDStr)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid parent_id"})
		}
		parentID = &pid
	}

	items, err := s.fileSvc.ListItems(wsID, parentID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, items)
}

func (s *Server) UploadFile(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	wsID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid workspace id"})
	}

	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "file is required"})
	}

	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer src.Close()

	parentIDStr := c.FormValue("parent_id")
	var parentID *uuid.UUID
	if parentIDStr != "" {
		pid, err := uuid.Parse(parentIDStr)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid parent_id"})
		}
		parentID = &pid
	}

	item, err := s.fileSvc.UploadFile(wsID, parentID, file.Filename, file.Header.Get("Content-Type"), src, file.Size, userID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	s.broadcastEvent(map[string]interface{}{
		"type":        "file.changed",
		"file_id":     item.ID.String(),
		"workspace_id": item.WorkspaceID.String(),
		"path":        item.Path,
	})

	return c.JSON(http.StatusCreated, item)
}

func (s *Server) GetItem(c echo.Context) error {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
	}

	item, err := s.fileSvc.GetItemByID(itemID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "file not found"})
	}

	return c.JSON(http.StatusOK, item)
}

func (s *Server) DownloadFile(c echo.Context) error {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
	}

	item, err := s.fileSvc.GetItemByID(itemID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "file not found"})
	}
	if item.Type != models.ItemTypeFile {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "item is not a file"})
	}

	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		err := s.fileSvc.DownloadFile(c.Request().Context(), itemID, pw)
		if err != nil {
			pw.CloseWithError(err)
		}
	}()

	return c.Stream(http.StatusOK, item.MimeType, pr)
}

// ---------- Versions & Sync ----------

func (s *Server) ListVersions(c echo.Context) error {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
	}

	versions, err := s.fileSvc.GetVersions(itemID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, versions)
}

func (s *Server) GetManifest(c echo.Context) error {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
	}

	version, err := s.fileSvc.GetLatestVersion(itemID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "version not found"})
	}

	chunks, err := s.fileSvc.GetVersionManifest(version.ID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"version_id": version.ID,
		"version":    version.Version,
		"checksum":   version.Checksum,
		"size":       version.Size,
		"chunks":     chunks,
	})
}

func (s *Server) GetFileContent(c echo.Context) error {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
	}

	item, err := s.fileSvc.GetItemByID(itemID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "file not found"})
	}
	if item.Type != models.ItemTypeFile {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "item is not a file"})
	}

	var buf bytes.Buffer
	if err := s.fileSvc.DownloadFile(c.Request().Context(), itemID, &buf); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.Blob(http.StatusOK, "text/plain; charset=utf-8", buf.Bytes())
}

func (s *Server) UpdateFileContent(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
	}

	item, err := s.fileSvc.GetItemByID(itemID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "file not found"})
	}
	if item.Type != models.ItemTypeFile {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "item is not a file"})
	}

	content, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "failed to read body"})
	}

	updated, err := s.fileSvc.UpdateFileContent(c.Request().Context(), itemID, content, userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	s.broadcastEvent(map[string]interface{}{
		"type":         "file.changed",
		"file_id":      updated.ID.String(),
		"workspace_id": updated.WorkspaceID.String(),
		"path":         updated.Path,
	})

	return c.JSON(http.StatusOK, updated)
}

func (s *Server) DownloadChunk(c echo.Context) error {
	hash := c.Param("hash")
	if hash == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "hash required"})
	}

	reader, err := s.fileSvc.GetChunkReader(c.Request().Context(), hash)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "chunk not found"})
	}
	defer reader.Close()

	return c.Stream(http.StatusOK, "application/octet-stream", reader)
}

func (s *Server) DownloadVersion(c echo.Context) error {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
	}
	versionID, err := uuid.Parse(c.Param("version_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid version id"})
	}

	item, err := s.fileSvc.GetItemByID(itemID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "file not found"})
	}
	if item.Type != models.ItemTypeFile {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "item is not a file"})
	}

	version, err := s.fileSvc.GetLatestVersion(item.ID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if version.ID != versionID {
		// Fetch the requested version
		var specific models.FileVersion
		if err := s.db.Conn.First(&specific, "id = ? AND file_item_id = ?", versionID, itemID).Error; err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "version not found"})
		}
		version = &specific
	}

	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		chunks, err := s.fileSvc.GetVersionManifest(version.ID)
		if err != nil {
			pw.CloseWithError(err)
			return
		}
		for _, fc := range chunks {
			reader, err := s.fileSvc.GetChunkReader(c.Request().Context(), fc.ChunkHash)
			if err != nil {
				pw.CloseWithError(err)
				return
			}
			if _, err := io.Copy(pw, reader); err != nil {
				reader.Close()
				pw.CloseWithError(err)
				return
			}
			reader.Close()
		}
	}()

	return c.Stream(http.StatusOK, item.MimeType, pr)
}

func (s *Server) RestoreVersion(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
	}
	versionID, err := uuid.Parse(c.Param("version_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid version id"})
	}

	version, err := s.fileSvc.RestoreVersion(c.Request().Context(), itemID, versionID, userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, version)
}

// SyncDiffRequest is sent by the client to discover missing chunks.
type SyncDiffRequest struct {
	WorkspaceID string              `json:"workspace_id"`
	Files       []ClientFileSummary `json:"files"`
}

// ClientFileSummary describes a file as known by the client.
type ClientFileSummary struct {
	Path     string   `json:"path"`
	Checksum string   `json:"checksum"`
	Chunks   []string `json:"chunks"`
}

// SyncDiffResponse tells the client what it needs to fetch.
type SyncDiffResponse struct {
	MissingChunks []string             `json:"missing_chunks"`
	RemoteFiles   []RemoteFileSummary  `json:"remote_files"`
}

// RemoteFileSummary describes a file on the server the client should have.
type RemoteFileSummary struct {
	ID       string   `json:"id"`
	Path     string   `json:"path"`
	Checksum string   `json:"checksum"`
	Chunks   []string `json:"chunks"`
}

func (s *Server) SyncDiff(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	var req SyncDiffRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	wsID, err := uuid.Parse(req.WorkspaceID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid workspace id"})
	}

	// TODO: verify workspace access.
	_ = userID

	var remoteItems []models.FileItem
	if err := s.db.Conn.Where("workspace_id = ? AND type = ? AND deleted_at IS NULL", wsID, models.ItemTypeFile).Find(&remoteItems).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	clientChunks := make(map[string]bool)
	clientFiles := make(map[string]ClientFileSummary)
	for _, f := range req.Files {
		clientFiles[f.Path] = f
		for _, h := range f.Chunks {
			clientChunks[h] = true
		}
	}

	var missingChunks []string
	remoteFiles := make([]RemoteFileSummary, 0, len(remoteItems))

	for _, item := range remoteItems {
		version, err := s.fileSvc.GetLatestVersion(item.ID)
		if err != nil {
			continue
		}

		chunks, err := s.fileSvc.GetVersionManifest(version.ID)
		if err != nil {
			continue
		}

		chunkHashes := make([]string, len(chunks))
		for i, ch := range chunks {
			chunkHashes[i] = ch.ChunkHash
		}

		remoteFiles = append(remoteFiles, RemoteFileSummary{
			ID:       item.ID.String(),
			Path:     item.Path,
			Checksum: version.Checksum,
			Chunks:   chunkHashes,
		})

		cf, ok := clientFiles[item.Path]
		if !ok || cf.Checksum != version.Checksum {
			for _, h := range chunkHashes {
				if !clientChunks[h] {
					missingChunks = append(missingChunks, h)
				}
			}
		}
	}

	return c.JSON(http.StatusOK, SyncDiffResponse{
		MissingChunks: missingChunks,
		RemoteFiles:   remoteFiles,
	})
}

// ---------- Health ----------

func (s *Server) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

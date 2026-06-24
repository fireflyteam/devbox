package api

import (
	"net/http"

	"devbox/backend/internal/merkle"
	"devbox/backend/internal/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// TreeResponse returns the server's Merkle tree for a workspace.
type TreeResponse struct {
	Root string          `json:"root"`
	Tree *merkle.TreeNode `json:"tree,omitempty"`
}

// TreeDiffRequest is sent by the client to compare its local tree.
type TreeDiffRequest struct {
	Entries []merkle.Entry `json:"entries"`
}

// TreeDiffResponse returns the comparison result.
type TreeDiffResponse struct {
	Root    string                    `json:"root"`
	Changed map[string]merkle.ChangeType `json:"changed"`
	Items   []services.TreeEntry      `json:"items"`
}

// GetWorkspaceTree returns the current Merkle tree for a workspace.
func (s *Server) GetWorkspaceTree(c echo.Context) error {
	workspaceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid workspace id"})
	}

	entries, err := s.fileSvc.ListWorkspaceTreeEntries(workspaceID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	merkleEntries := make([]merkle.Entry, len(entries))
	for i, e := range entries {
		merkleEntries[i] = e.Entry
	}

	includeTree := c.QueryParam("tree") == "true"
	resp := TreeResponse{Root: merkle.RootHash(merkleEntries)}
	if includeTree {
		resp.Tree = merkle.BuildTree(merkleEntries)
	}

	return c.JSON(http.StatusOK, resp)
}

// DiffWorkspaceTree compares the client's tree entries to the server's tree.
func (s *Server) DiffWorkspaceTree(c echo.Context) error {
	workspaceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid workspace id"})
	}

	var req TreeDiffRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	serverEntries, err := s.fileSvc.ListWorkspaceTreeEntries(workspaceID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	serverMerkle := make([]merkle.Entry, len(serverEntries))
	for i, e := range serverEntries {
		serverMerkle[i] = e.Entry
	}

	changed := merkle.Diff(req.Entries, serverMerkle)

	// Include server metadata for changed paths that exist on the server
	// (modified or deleted from the client's perspective).
	changedItems := make([]services.TreeEntry, 0)
	serverByPath := make(map[string]services.TreeEntry, len(serverEntries))
	for _, e := range serverEntries {
		serverByPath[e.Entry.Path] = e
	}
	for path, changeType := range changed {
		if changeType == merkle.ChangeAdded {
			continue
		}
		if e, ok := serverByPath[path]; ok {
			changedItems = append(changedItems, e)
		}
	}

	return c.JSON(http.StatusOK, TreeDiffResponse{
		Root:    merkle.RootHash(serverMerkle),
		Changed: changed,
		Items:   changedItems,
	})
}

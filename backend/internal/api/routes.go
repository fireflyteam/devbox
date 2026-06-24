package api

import "github.com/labstack/echo/v4"

// RegisterRoutes sets up all HTTP routes.
func (s *Server) RegisterRoutes(e *echo.Echo) {
	// Public routes
	e.GET("/health", s.Health)
	e.POST("/api/auth/register", s.Register)
	e.POST("/api/auth/login", s.Login)

	// Public share links
	e.GET("/share/:token", s.AccessSharedItem)
	e.GET("/share/:token/download", s.DownloadSharedItem)

	// Authenticated routes
	api := e.Group("/api")
	api.Use(s.JWTMiddleware())

	api.GET("/me", s.Me)
	api.GET("/organizations", s.ListOrganizations)

	api.POST("/workspaces", s.CreateWorkspace)
	api.GET("/workspaces", s.ListWorkspaces)

	api.GET("/workspaces/:id/items", s.ListItems, s.RequireWorkspaceRole("viewer"))
	api.POST("/workspaces/:id/items", s.CreateFolder, s.RequireWorkspaceRole("editor"))
	api.POST("/workspaces/:id/upload", s.UploadFile, s.RequireWorkspaceRole("editor"))
	api.GET("/workspaces/:id/tree", s.GetWorkspaceTree, s.RequireWorkspaceRole("viewer"))
	api.POST("/workspaces/:id/tree/diff", s.DiffWorkspaceTree, s.RequireWorkspaceRole("viewer"))

	api.GET("/items/:id", s.GetItem, s.RequireItemRole("viewer"))
	api.GET("/items/:id/download", s.DownloadFile, s.RequireItemRole("viewer"))
	api.GET("/items/:id/content", s.GetFileContent, s.RequireItemRole("viewer"))
	api.PUT("/items/:id/content", s.UpdateFileContent, s.RequireItemRole("editor"))
	api.GET("/items/:id/versions", s.ListVersions, s.RequireItemRole("viewer"))
	api.POST("/items/:id/merge", s.MergeFileVersions, s.RequireItemRole("editor"))
	api.GET("/items/:id/manifest", s.GetManifest, s.RequireItemRole("viewer"))
	api.GET("/items/:id/versions/:version_id/download", s.DownloadVersion, s.RequireItemRole("viewer"))
	api.POST("/items/:id/versions/:version_id/restore", s.RestoreVersion, s.RequireItemRole("editor"))

	api.GET("/chunks/:hash", s.DownloadChunk)
	api.POST("/sync/diff", s.SyncDiff)

	api.GET("/items/:id/comments", s.ListComments, s.RequireItemRole("viewer"))
	api.POST("/items/:id/comments", s.CreateComment, s.RequireItemRole("editor"))
	api.PATCH("/comments/:comment_id", s.UpdateComment)
	api.DELETE("/comments/:comment_id", s.DeleteComment)

	api.GET("/items/:id/shares", s.ListShareLinks, s.RequireItemRole("viewer"))
	api.POST("/items/:id/shares", s.CreateShareLink, s.RequireItemRole("editor"))
	api.DELETE("/shares/:link_id", s.DeleteShareLink)

	api.GET("/events", s.EventsHandler)
	api.GET("/ws", s.WebSocketHandler)

	api.GET("/organizations/:id/members", s.ListMembers, s.RequireOrgRole("admin"))
	api.POST("/organizations/:id/members", s.InviteMember, s.RequireOrgRole("admin"))
	api.DELETE("/organizations/:id/members/:user_id", s.RemoveMember, s.RequireOrgRole("admin"))
}

package api

import (
	"devbox/backend/internal/auth"
	"devbox/backend/internal/config"
	"devbox/backend/internal/db"
	"devbox/backend/internal/services"
	"devbox/backend/internal/storage"
)

// Server holds all dependencies for HTTP handlers.
type Server struct {
	cfg        *config.Config
	db         *db.DB
	authSvc    *auth.Service
	storageSvc *storage.Service
	orgSvc     *services.OrganizationService
	wsSvc      *services.WorkspaceService
	fileSvc    *services.FileService
	commentSvc *services.CommentService
	shareSvc   *services.ShareService
	eventHub   *EventHub
}

// NewServer builds a new server with all dependencies.
func NewServer(cfg *config.Config, database *db.DB, storageSvc *storage.Service) *Server {
	return &Server{
		cfg:        cfg,
		db:         database,
		authSvc:    auth.NewService(database.Conn, cfg.JWTSecret),
		storageSvc: storageSvc,
		orgSvc:     services.NewOrganizationService(database.Conn),
		wsSvc:      services.NewWorkspaceService(database.Conn),
		fileSvc:    services.NewFileService(database.Conn, storageSvc),
		commentSvc: services.NewCommentService(database.Conn),
		shareSvc:   services.NewShareService(database.Conn),
		eventHub:   NewEventHub(),
	}
}

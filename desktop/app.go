package main

import (
	"context"
	"fmt"
	"os"

	"devbox-desktop/internal/api"
	"devbox-desktop/internal/sync"
)

// App struct
type App struct {
	ctx    context.Context
	client *api.Client
	engine *sync.Engine
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		client: api.NewClient("http://localhost:8080"),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Login authenticates with the DevBox server.
func (a *App) Login(email, password string) (string, error) {
	res, err := a.client.Login(email, password)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Logged in as %s", res.User.Email), nil
}

// SetServerURL changes the backend URL.
func (a *App) SetServerURL(url string) {
	a.client.BaseURL = url
}

// ListWorkspaces returns the user's workspaces.
func (a *App) ListWorkspaces() ([]api.Workspace, error) {
	return a.client.ListWorkspaces()
}

// StartSync starts syncing a local folder with a workspace.
func (a *App) StartSync(workspaceID, folderPath string) (string, error) {
	if _, err := os.Stat(folderPath); err != nil {
		return "", fmt.Errorf("invalid folder path: %w", err)
	}

	if a.engine != nil {
		a.engine.Stop()
	}

	a.engine = sync.NewEngine(a.client, workspaceID, folderPath)
	if err := a.engine.Start(); err != nil {
		return "", err
	}

	return "Sync started", nil
}

// StopSync stops the sync engine.
func (a *App) StopSync() string {
	if a.engine != nil {
		a.engine.Stop()
		a.engine = nil
	}
	return "Sync stopped"
}

// SyncStatus returns the current sync engine status.
func (a *App) SyncStatus() string {
	if a.engine == nil {
		return "not running"
	}
	return a.engine.Status()
}

// TriggerSync forces an immediate sync.
func (a *App) TriggerSync() string {
	if a.engine == nil {
		return "sync not running"
	}
	go a.engine.Sync()
	return "sync triggered"
}

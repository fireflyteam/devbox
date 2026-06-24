package sync

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"devbox-desktop/internal/api"

	"github.com/fsnotify/fsnotify"
)

// IndexEntry records the state of a synced file.
type IndexEntry struct {
	Path      string `json:"path"`
	ItemID    string `json:"item_id"`
	Checksum  string `json:"checksum"`
	ModTime   int64  `json:"mod_time"`
	Version   int    `json:"version"`
	IsDeleted bool   `json:"is_deleted"`
}

// Engine performs bidirectional folder sync.
type Engine struct {
	client      *api.Client
	workspaceID string
	syncDir     string
	indexPath   string
	index       map[string]IndexEntry
	mu          sync.RWMutex
	syncMu      sync.Mutex
	isSyncing   bool
	watcher     *fsnotify.Watcher
	ctx         context.Context
	cancel      context.CancelFunc
	running     bool
	status      string
}

// NewEngine creates a sync engine.
func NewEngine(client *api.Client, workspaceID, syncDir string) *Engine {
	return &Engine{
		client:      client,
		workspaceID: workspaceID,
		syncDir:     syncDir,
		indexPath:   filepath.Join(syncDir, ".devbox", "index.json"),
		index:       make(map[string]IndexEntry),
		status:      "idle",
	}
}

// Status returns the current sync status.
func (e *Engine) Status() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.status
}

// Start begins watching and periodic syncing.
func (e *Engine) Start() error {
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return nil
	}
	e.running = true
	e.status = "starting"
	e.mu.Unlock()

	if err := os.MkdirAll(filepath.Join(e.syncDir, ".devbox"), 0755); err != nil {
		return err
	}
	if err := e.loadIndex(); err != nil {
		return err
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	e.watcher = watcher

	// Watch sync directory recursively, excluding .devbox.
	if err := e.watchRecursive(e.syncDir); err != nil {
		return err
	}

	e.ctx, e.cancel = context.WithCancel(context.Background())

	go e.watchLoop()
	go e.periodicSync()

	// Initial sync.
	go e.Sync()

	return nil
}

// Stop halts the engine.
func (e *Engine) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.running {
		return
	}
	e.running = false
	e.status = "stopped"
	if e.cancel != nil {
		e.cancel()
	}
	if e.watcher != nil {
		e.watcher.Close()
	}
}

func (e *Engine) setStatus(status string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.status = status
}

func (e *Engine) watchRecursive(dir string) error {
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(path, filepath.Join(e.syncDir, ".devbox")) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.IsDir() {
			return e.watcher.Add(path)
		}
		return nil
	})
}

func (e *Engine) watchLoop() {
	debounce := time.NewTimer(0)
	<-debounce.C
	syncPending := false

	for {
		select {
		case <-e.ctx.Done():
			return
		case event, ok := <-e.watcher.Events:
			if !ok {
				return
			}
			if e.shouldIgnorePath(event.Name) {
				continue
			}
			if event.Op&fsnotify.Create == fsnotify.Create {
				info, err := os.Stat(event.Name)
				if err == nil && info.IsDir() {
					e.watcher.Add(event.Name)
				}
			}
			syncPending = true
			debounce.Reset(2 * time.Second)
		case err, ok := <-e.watcher.Errors:
			if !ok {
				return
			}
			fmt.Println("fsnotify error:", err)
		case <-debounce.C:
			if syncPending && !e.isCurrentlySyncing() {
				syncPending = false
				go e.Sync()
			}
		}
	}
}

func (e *Engine) shouldIgnorePath(path string) bool {
	rel, _ := filepath.Rel(e.syncDir, path)
	rel = filepath.ToSlash(rel)
	if rel == "." || strings.HasPrefix(rel, ".devbox") {
		return true
	}
	if strings.Contains(rel, ".conflict-") {
		return true
	}
	return false
}

func (e *Engine) isCurrentlySyncing() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.isSyncing
}

func (e *Engine) periodicSync() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-e.ctx.Done():
			return
		case <-ticker.C:
			e.Sync()
		}
	}
}

// LocalFile describes a local file discovered during scan.
type LocalFile struct {
	RelPath  string
	AbsPath  string
	Checksum string
	ModTime  int64
}

// Sync performs a full bidirectional synchronization using Merkle-tree diffing.
func (e *Engine) Sync() error {
	e.syncMu.Lock()
	defer e.syncMu.Unlock()

	e.mu.Lock()
	e.isSyncing = true
	e.status = "syncing"
	e.mu.Unlock()

	defer func() {
		e.mu.Lock()
		e.isSyncing = false
		e.status = "idle"
		e.mu.Unlock()
	}()

	ignore, err := e.loadIgnoreRules()
	if err != nil {
		return err
	}

	localEntries, localFiles, err := e.scanLocalTree(ignore)
	if err != nil {
		return fmt.Errorf("scan local tree: %w", err)
	}

	diff, err := e.client.DiffWorkspaceTree(e.workspaceID, localEntries)
	if err != nil {
		return fmt.Errorf("tree diff: %w", err)
	}

	localByPath := make(map[string]LocalFile)
	for _, f := range localFiles {
		localByPath[f.RelPath] = f
	}

	serverByPath := make(map[string]api.TreeEntry)
	for _, item := range diff.Items {
		serverByPath[item.Path] = item
	}

	e.mu.RLock()
	previousIndex := make(map[string]IndexEntry, len(e.index))
	for k, v := range e.index {
		previousIndex[k] = v
	}
	e.mu.RUnlock()

	newIndex := make(map[string]IndexEntry)

	// Process every path that differs between client and server.
	for path, changeType := range diff.Changed {
		change, _ := changeType.(string)
		local, hasLocal := localByPath[path]
		server, hasServer := serverByPath[path]
		previous, hasPrevious := previousIndex[path]

		switch change {
		case "added":
			// Client has the path, server is missing. Upload it unless it was
			// previously deleted locally.
			if !hasLocal {
				continue
			}
			if hasPrevious && previous.IsDeleted {
				continue
			}
			item, err := e.uploadLocalFile(local)
			if err != nil {
				fmt.Println("upload failed:", path, err)
				continue
			}
			// Use the server-returned path so the index matches remote state.
			newIndex[item.Path] = IndexEntry{
				Path:     item.Path,
				ItemID:   item.ID,
				Checksum: local.Checksum,
				ModTime:  local.ModTime,
			}

		case "modified":
			// Both sides have the path but content differs.
			if !hasServer || !hasLocal {
				continue
			}
			if server.Type == "folder" {
				continue
			}
			localChanged := hasPrevious && previous.Checksum != local.Checksum
			remoteChanged := !hasPrevious || previous.ItemID != server.ItemID || previous.Checksum != server.Checksum

			if !localChanged && remoteChanged {
				if err := e.downloadRemoteFile(server.ItemID, path); err != nil {
					fmt.Println("download failed:", path, err)
					continue
				}
				newIndex[path] = IndexEntry{
					Path:     path,
					ItemID:   server.ItemID,
					Checksum: server.Checksum,
					ModTime:  time.Now().Unix(),
				}
			} else if localChanged && !remoteChanged {
				item, err := e.uploadLocalFile(local)
				if err != nil {
					fmt.Println("upload failed:", path, err)
					continue
				}
				newIndex[item.Path] = IndexEntry{
					Path:     item.Path,
					ItemID:   item.ID,
					Checksum: local.Checksum,
					ModTime:  local.ModTime,
				}
			} else if localChanged && remoteChanged {
				if err := e.handleConflict(local, server.ItemID, server.Checksum); err != nil {
					fmt.Println("conflict handling failed:", path, err)
				}
				newIndex[path] = IndexEntry{
					Path:     path,
					ItemID:   server.ItemID,
					Checksum: server.Checksum,
					ModTime:  time.Now().Unix(),
				}
			} else {
				// No effective change after all; preserve previous index.
				if hasPrevious {
					newIndex[path] = previous
				}
			}

		case "deleted":
			// Server has the path, client is missing.
			if !hasServer {
				continue
			}
			if server.Type == "folder" {
				// Ensure local folder exists for files that may be downloaded later.
				localPath := filepath.Join(e.syncDir, strings.TrimPrefix(path, "/"))
				_ = os.MkdirAll(localPath, 0755)
				continue
			}
			if hasPrevious && !previous.IsDeleted {
				// Local previously had the file and deleted it. Mark deleted.
				entry := previous
				entry.IsDeleted = true
				newIndex[path] = entry
				// TODO: propagate deletion to server when delete API exists.
				continue
			}
			// File exists on server but was never synced locally; download it.
			if err := e.downloadRemoteFile(server.ItemID, path); err != nil {
				fmt.Println("download failed:", path, err)
				continue
			}
			newIndex[path] = IndexEntry{
				Path:     path,
				ItemID:   server.ItemID,
				Checksum: server.Checksum,
				ModTime:  time.Now().Unix(),
			}
		}
	}

	// Preserve entries that are unchanged on both sides.
	for path, entry := range previousIndex {
		if _, ok := newIndex[path]; ok {
			continue
		}
		if _, ok := diff.Changed[path]; ok {
			continue
		}
		newIndex[path] = entry
	}

	e.mu.Lock()
	e.index = newIndex
	e.mu.Unlock()

	return e.saveIndex()
}

func (e *Engine) scanLocalTree(ignore *IgnoreRules) ([]api.TreeEntry, []LocalFile, error) {
	var entries []api.TreeEntry
	var files []LocalFile

	err := filepath.Walk(e.syncDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(e.syncDir, path)
		rel = filepath.ToSlash(rel)
		if rel == "." || strings.HasPrefix(rel, ".devbox") {
			return nil
		}
		if strings.Contains(rel, ".conflict-") {
			return nil
		}
		if ignore.Matches(rel) {
			return nil
		}

		entryPath := "/" + rel
		if info.IsDir() {
			entries = append(entries, api.TreeEntry{
				Path: entryPath,
				Type: "folder",
			})
			return nil
		}

		checksum, err := hashFile(path)
		if err != nil {
			return err
		}
		entries = append(entries, api.TreeEntry{
			Path:     entryPath,
			Type:     "file",
			Size:     info.Size(),
			Checksum: checksum,
		})
		files = append(files, LocalFile{
			RelPath:  entryPath,
			AbsPath:  path,
			Checksum: checksum,
			ModTime:  info.ModTime().Unix(),
		})
		return nil
	})

	return entries, files, err
}

func (e *Engine) uploadLocalFile(file LocalFile) (*api.FileItem, error) {
	if err := e.ensureRemoteParent(file.RelPath); err != nil {
		return nil, err
	}
	return e.client.UploadFile(e.workspaceID, "", file.AbsPath)
}

func (e *Engine) downloadRemoteFile(itemID, remotePath string) error {
	localPath := filepath.Join(e.syncDir, strings.TrimPrefix(remotePath, "/"))
	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return err
	}

	reader, err := e.client.DownloadFile(itemID)
	if err != nil {
		return err
	}
	defer reader.Close()

	tmp := localPath + ".devbox-tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, reader); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	out.Close()

	return os.Rename(tmp, localPath)
}

func (e *Engine) handleConflict(local LocalFile, remoteItemID, remoteChecksum string) error {
	conflictPath := local.AbsPath + ".conflict-" + time.Now().Format("20060102-150405")
	if err := copyFile(local.AbsPath, conflictPath); err != nil {
		return err
	}
	return e.downloadRemoteFile(remoteItemID, local.RelPath)
}

func (e *Engine) ensureRemoteParent(relPath string) error {
	dir := filepath.ToSlash(filepath.Dir(relPath))
	if dir == "/" || dir == "." {
		return nil
	}
	// TODO: recursively ensure parent folders. For now the backend accepts
	// uploads at the workspace root if parent_id is empty.
	return nil
}

func (e *Engine) loadIndex() error {
	data, err := os.ReadFile(e.indexPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var entries []IndexEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return err
	}
	for _, entry := range entries {
		e.index[entry.Path] = entry
	}
	return nil
}

func (e *Engine) saveIndex() error {
	e.mu.RLock()
	entries := make([]IndexEntry, 0, len(e.index))
	for _, e := range e.index {
		entries = append(entries, e)
	}
	e.mu.RUnlock()

	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(e.indexPath, data, 0644)
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

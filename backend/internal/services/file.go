package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"devbox/backend/internal/chunking"
	"devbox/backend/internal/compression"
	"devbox/backend/internal/merkle"
	"devbox/backend/internal/merge"
	"devbox/backend/internal/models"
	"devbox/backend/internal/storage"

	"github.com/google/uuid"
	ignore "github.com/sabhiram/go-gitignore"
	"gorm.io/gorm"
)

// FileService manages file/folder metadata and storage.
type FileService struct {
	db      *gorm.DB
	storage *storage.Service
}

// NewFileService creates a new file service.
func NewFileService(db *gorm.DB, storage *storage.Service) *FileService {
	return &FileService{db: db, storage: storage}
}

// CreateFolder creates a new folder metadata entry.
func (s *FileService) CreateFolder(workspaceID uuid.UUID, parentID *uuid.UUID, name string, userID uuid.UUID) (*models.FileItem, error) {
	parentPath := "/"
	if parentID != nil {
		var parent models.FileItem
		if err := s.db.First(&parent, "id = ? AND workspace_id = ?", parentID, workspaceID).Error; err != nil {
			return nil, err
		}
		if parent.Type != models.ItemTypeFolder {
			return nil, errors.New("parent is not a folder")
		}
		parentPath = parent.Path
	}

	itemPath := path.Join(parentPath, name)
	if !strings.HasPrefix(itemPath, "/") {
		itemPath = "/" + itemPath
	}

	item := models.FileItem{
		WorkspaceID: workspaceID,
		ParentID:    parentID,
		Type:        models.ItemTypeFolder,
		Name:        name,
		Path:        itemPath,
		CreatedBy:   userID,
		UpdatedBy:   userID,
	}

	if err := s.db.Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// ListItems returns direct children of a folder.
func (s *FileService) ListItems(workspaceID uuid.UUID, parentID *uuid.UUID) ([]models.FileItem, error) {
	var items []models.FileItem
	query := s.db.Where("workspace_id = ?", workspaceID)
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", parentID)
	}
	err := query.Order("type DESC, name ASC").Find(&items).Error
	return items, err
}

// TreeEntry is a Merkle entry with the associated file item ID.
type TreeEntry struct {
	merkle.Entry
	ItemID uuid.UUID `json:"item_id"`
}

// ListWorkspaceTreeEntries returns all non-deleted file/folder entries in a
// workspace formatted for Merkle-tree computation.
func (s *FileService) ListWorkspaceTreeEntries(workspaceID uuid.UUID) ([]TreeEntry, error) {
	var items []models.FileItem
	if err := s.db.Where("workspace_id = ? AND deleted_at IS NULL", workspaceID).
		Order("path ASC").Find(&items).Error; err != nil {
		return nil, err
	}

	entries := make([]TreeEntry, 0, len(items))
	for _, item := range items {
		var checksum string
		if item.Type == models.ItemTypeFile {
			checksum = item.Checksum
		}
		entryType := merkle.NodeTypeFile
		if item.Type == models.ItemTypeFolder {
			entryType = merkle.NodeTypeFolder
		}
		entries = append(entries, TreeEntry{
			Entry: merkle.Entry{
				Path:     item.Path,
				Type:     entryType,
				Size:     item.Size,
				Checksum: checksum,
			},
			ItemID: item.ID,
		})
	}
	return entries, nil
}

// GetItemByID fetches a single file item.
func (s *FileService) GetItemByID(id uuid.UUID) (*models.FileItem, error) {
	var item models.FileItem
	if err := s.db.First(&item, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// UploadFile stores a file using chunked CAS and creates metadata + version records.
func (s *FileService) UploadFile(workspaceID uuid.UUID, parentID *uuid.UUID, name string, contentType string, reader io.Reader, size int64, userID uuid.UUID) (*models.FileItem, error) {
	parentPath := "/"
	if parentID != nil {
		var parent models.FileItem
		if err := s.db.First(&parent, "id = ? AND workspace_id = ?", parentID, workspaceID).Error; err != nil {
			return nil, err
		}
		parentPath = parent.Path
	}

	itemPath := path.Join(parentPath, name)
	if !strings.HasPrefix(itemPath, "/") {
		itemPath = "/" + itemPath
	}

	if ignored, err := s.isPathIgnored(workspaceID, itemPath); err != nil {
		return nil, err
	} else if ignored {
		return nil, fmt.Errorf("path matches .gitignore rules")
	}

	// Read file fully for chunking (Phase 1; streaming chunking in Phase 4).
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read upload: %w", err)
	}

	chunks, err := chunking.Split(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to chunk file: %w", err)
	}

	// If file is tiny and chunking returns nothing, create one chunk.
	if len(chunks) == 0 {
		chunks = []chunking.Chunk{{
			Hash: s.hashBytes(data),
			Data: data,
			Size: int64(len(data)),
		}}
	}

	// Store missing chunks.
	for _, chunk := range chunks {
		if err := s.ensureChunkStored(context.Background(), chunk); err != nil {
			return nil, err
		}
	}

	fileHash := s.hashBytes(data)

	// Upsert file item (a new file or an update to an existing file).
	item, err := s.upsertFileItem(workspaceID, parentID, name, itemPath, int64(len(data)), contentType, fileHash, userID)
	if err != nil {
		return nil, err
	}

	// Create new version with chunk references.
	version := models.FileVersion{
		FileItemID: item.ID,
		Version:    item.VersionCount + 1,
		Size:       int64(len(data)),
		Checksum:   fileHash,
		CreatedBy:  userID,
	}
	if err := s.db.Create(&version).Error; err != nil {
		return nil, err
	}

	for i, chunk := range chunks {
		fc := models.FileChunk{
			FileVersionID: version.ID,
			ChunkHash:     chunk.Hash,
			Position:      i,
			Size:          chunk.Size,
		}
		if err := s.db.Create(&fc).Error; err != nil {
			return nil, err
		}
	}

	// Update item metadata to point to latest version.
	item.Size = int64(len(data))
	item.Checksum = fileHash
	item.MimeType = contentType
	item.UpdatedBy = userID
	item.VersionCount++
	if err := s.db.Save(&item).Error; err != nil {
		return nil, err
	}

	return item, nil
}

// upsertFileItem finds or creates a file item and returns the current version count.
func (s *FileService) upsertFileItem(workspaceID uuid.UUID, parentID *uuid.UUID, name, itemPath string, size int64, mimeType, checksum string, userID uuid.UUID) (*models.FileItem, error) {
	var item models.FileItem
	err := s.db.Where("workspace_id = ? AND path = ? AND deleted_at IS NULL", workspaceID, itemPath).First(&item).Error
	if err == nil {
		// Existing file: increment version count.
		var latest models.FileVersion
		if err := s.db.Where("file_item_id = ?", item.ID).Order("version DESC").First(&latest).Error; err != nil {
			return nil, err
		}
		item.VersionCount = latest.Version
		return &item, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// New file.
	item = models.FileItem{
		WorkspaceID: workspaceID,
		ParentID:    parentID,
		Type:        models.ItemTypeFile,
		Name:        name,
		Path:        itemPath,
		Size:        size,
		MimeType:    mimeType,
		Checksum:    checksum,
		CreatedBy:   userID,
		UpdatedBy:   userID,
		VersionCount: 0,
	}
	if err := s.db.Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// ensureChunkStored uploads a chunk if it doesn't already exist in the database.
// Chunks are content-addressed by their uncompressed hash and are optionally
// compressed with zstd before upload.
func (s *FileService) ensureChunkStored(ctx context.Context, chunk chunking.Chunk) error {
	var existing models.Chunk
	if err := s.db.First(&existing, "hash = ?", chunk.Hash).Error; err == nil {
		return nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	data := chunk.Data
	compressionType := ""
	compressed, used, err := compression.CompressIfSmaller(chunk.Data)
	if err != nil {
		return fmt.Errorf("failed to compress chunk %s: %w", chunk.Hash, err)
	}
	if used {
		data = compressed
		compressionType = compression.TypeZstd
	}

	if err := s.storage.PutChunk(ctx, chunk.Hash, data); err != nil {
		return fmt.Errorf("failed to store chunk %s: %w", chunk.Hash, err)
	}

	return s.db.Create(&models.Chunk{
		Hash:        chunk.Hash,
		Size:        chunk.Size,
		Compression: compressionType,
	}).Error
}

// DownloadFile writes the latest file version to the given writer.
func (s *FileService) DownloadFile(ctx context.Context, itemID uuid.UUID, w io.Writer) error {
	item, err := s.GetItemByID(itemID)
	if err != nil {
		return err
	}
	if item.Type != models.ItemTypeFile {
		return errors.New("item is not a file")
	}

	version, err := s.GetLatestVersion(item.ID)
	if err != nil {
		return err
	}

	return s.downloadVersion(ctx, version, w)
}

// downloadVersion reassembles a specific file version.
func (s *FileService) downloadVersion(ctx context.Context, version *models.FileVersion, w io.Writer) error {
	var fileChunks []models.FileChunk
	if err := s.db.Where("file_version_id = ?", version.ID).Order("position ASC").Find(&fileChunks).Error; err != nil {
		return err
	}

	chunkHashes := make([]string, len(fileChunks))
	for i, fc := range fileChunks {
		chunkHashes[i] = fc.ChunkHash
	}

	var chunks []models.Chunk
	if err := s.db.Where("hash IN ?", chunkHashes).Find(&chunks).Error; err != nil {
		return err
	}
	compressionByHash := make(map[string]string, len(chunks))
	for _, c := range chunks {
		compressionByHash[c.Hash] = c.Compression
	}

	for _, fc := range fileChunks {
		reader, err := s.storage.GetChunk(ctx, fc.ChunkHash)
		if err != nil {
			return err
		}
		data, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			return err
		}
		if compressionByHash[fc.ChunkHash] == compression.TypeZstd {
			data, err = compression.Decompress(data)
			if err != nil {
				return fmt.Errorf("failed to decompress chunk %s: %w", fc.ChunkHash, err)
			}
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	return nil
}

// GetLatestVersion returns the most recent version of a file.
func (s *FileService) GetLatestVersion(itemID uuid.UUID) (*models.FileVersion, error) {
	var version models.FileVersion
	if err := s.db.Where("file_item_id = ?", itemID).Order("version DESC").Preload("Chunks").First(&version).Error; err != nil {
		return nil, err
	}
	return &version, nil
}

// GetVersionManifest returns the chunk hashes for a file version.
func (s *FileService) GetVersionManifest(versionID uuid.UUID) ([]models.FileChunk, error) {
	var chunks []models.FileChunk
	err := s.db.Where("file_version_id = ?", versionID).Order("position ASC").Find(&chunks).Error
	return chunks, err
}

// GetVersions returns all versions of a file.
func (s *FileService) GetVersions(itemID uuid.UUID) ([]models.FileVersion, error) {
	var versions []models.FileVersion
	err := s.db.Where("file_item_id = ?", itemID).Order("version DESC").Preload("Chunks").Find(&versions).Error
	return versions, err
}

// RestoreVersion creates a new version that is a copy of the given old version.
func (s *FileService) RestoreVersion(ctx context.Context, itemID, versionID uuid.UUID, userID uuid.UUID) (*models.FileVersion, error) {
	item, err := s.GetItemByID(itemID)
	if err != nil {
		return nil, err
	}
	if item.Type != models.ItemTypeFile {
		return nil, errors.New("item is not a file")
	}

	var source models.FileVersion
	if err := s.db.Where("id = ? AND file_item_id = ?", versionID, itemID).First(&source).Error; err != nil {
		return nil, err
	}

	chunks, err := s.GetVersionManifest(source.ID)
	if err != nil {
		return nil, err
	}

	newVersion := models.FileVersion{
		FileItemID: item.ID,
		Version:    item.VersionCount + 1,
		Size:       source.Size,
		Checksum:   source.Checksum,
		CreatedBy:  userID,
	}
	if err := s.db.Create(&newVersion).Error; err != nil {
		return nil, err
	}

	for _, fc := range chunks {
		newChunk := models.FileChunk{
			FileVersionID: newVersion.ID,
			ChunkHash:     fc.ChunkHash,
			Position:      fc.Position,
			Size:          fc.Size,
		}
		if err := s.db.Create(&newChunk).Error; err != nil {
			return nil, err
		}
	}

	item.Size = source.Size
	item.Checksum = source.Checksum
	item.VersionCount++
	item.UpdatedBy = userID
	if err := s.db.Save(&item).Error; err != nil {
		return nil, err
	}

	return &newVersion, nil
}

// PreviewMerge returns the auto-merged content of three file versions without
// creating a new version.
func (s *FileService) PreviewMerge(ctx context.Context, itemID, baseVersionID, localVersionID, remoteVersionID uuid.UUID) (string, error) {
	baseContent, err := s.versionContent(ctx, itemID, baseVersionID)
	if err != nil {
		return "", fmt.Errorf("base version: %w", err)
	}
	localContent, err := s.versionContent(ctx, itemID, localVersionID)
	if err != nil {
		return "", fmt.Errorf("local version: %w", err)
	}
	remoteContent, err := s.versionContent(ctx, itemID, remoteVersionID)
	if err != nil {
		return "", fmt.Errorf("remote version: %w", err)
	}

	res := merge.ThreeWay(string(baseContent), string(localContent), string(remoteContent))
	return res.Content, nil
}

// MergeVersions combines three file versions (base, local, remote) into a new
// version. If resolvedContent is non-nil, it is used as the merge result.
// Otherwise a line-based three-way merge is performed and any conflicts are
// preserved as Git-style conflict markers.
func (s *FileService) MergeVersions(ctx context.Context, itemID, baseVersionID, localVersionID, remoteVersionID uuid.UUID, resolvedContent *string, userID uuid.UUID) (*models.FileVersion, error) {
	item, err := s.GetItemByID(itemID)
	if err != nil {
		return nil, err
	}
	if item.Type != models.ItemTypeFile {
		return nil, errors.New("item is not a file")
	}

	baseContent, err := s.versionContent(ctx, itemID, baseVersionID)
	if err != nil {
		return nil, fmt.Errorf("base version: %w", err)
	}
	localContent, err := s.versionContent(ctx, itemID, localVersionID)
	if err != nil {
		return nil, fmt.Errorf("local version: %w", err)
	}
	remoteContent, err := s.versionContent(ctx, itemID, remoteVersionID)
	if err != nil {
		return nil, fmt.Errorf("remote version: %w", err)
	}

	var result string
	var hasConflict bool
	if resolvedContent != nil {
		result = *resolvedContent
		hasConflict = merge.HasConflictMarkers(result)
	} else {
		res := merge.ThreeWay(string(baseContent), string(localContent), string(remoteContent))
		result = res.Content
		hasConflict = res.HasConflict
	}

	// Conflict-marker merges are still persisted so the user can continue editing.
	item, err = s.saveFileContent(ctx, item, []byte(result), userID)
	if err != nil {
		return nil, err
	}

	latest, err := s.GetLatestVersion(item.ID)
	if err != nil {
		return nil, err
	}

	// Store merge metadata so the frontend can show the source versions.
	if !hasConflict {
		latest.MergeBaseVersionID = &baseVersionID
		latest.MergeLocalVersionID = &localVersionID
		latest.MergeRemoteVersionID = &remoteVersionID
		if err := s.db.Save(latest).Error; err != nil {
			return nil, err
		}
	}

	return latest, nil
}

func (s *FileService) versionContent(ctx context.Context, itemID, versionID uuid.UUID) ([]byte, error) {
	var version models.FileVersion
	if err := s.db.Where("id = ? AND file_item_id = ?", versionID, itemID).First(&version).Error; err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := s.downloadVersion(ctx, &version, &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GetChunkReader returns a reader for a specific chunk, transparently
// decompressing zstd-compressed chunks.
func (s *FileService) GetChunkReader(ctx context.Context, hash string) (io.ReadCloser, error) {
	var chunk models.Chunk
	if err := s.db.First(&chunk, "hash = ?", hash).Error; err != nil {
		return nil, err
	}

	reader, err := s.storage.GetChunk(ctx, hash)
	if err != nil {
		return nil, err
	}

	if chunk.Compression != compression.TypeZstd {
		return reader, nil
	}

	data, err := io.ReadAll(reader)
	reader.Close()
	if err != nil {
		return nil, err
	}
	data, err = compression.Decompress(data)
	if err != nil {
		return nil, fmt.Errorf("failed to decompress chunk %s: %w", hash, err)
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

// UpdateFileContent saves new content for a file, creating a new version.
func (s *FileService) UpdateFileContent(ctx context.Context, itemID uuid.UUID, content []byte, userID uuid.UUID) (*models.FileItem, error) {
	item, err := s.GetItemByID(itemID)
	if err != nil {
		return nil, err
	}
	if item.Type != models.ItemTypeFile {
		return nil, errors.New("item is not a file")
	}

	return s.saveFileContent(ctx, item, content, userID)
}

func (s *FileService) saveFileContent(ctx context.Context, item *models.FileItem, content []byte, userID uuid.UUID) (*models.FileItem, error) {
	chunks, err := chunking.Split(bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("failed to chunk file: %w", err)
	}
	if len(chunks) == 0 {
		chunks = []chunking.Chunk{{
			Hash: s.hashBytes(content),
			Data: content,
			Size: int64(len(content)),
		}}
	}

	for _, chunk := range chunks {
		if err := s.ensureChunkStored(ctx, chunk); err != nil {
			return nil, err
		}
	}

	checksum := s.hashBytes(content)

	version := models.FileVersion{
		FileItemID: item.ID,
		Version:    item.VersionCount + 1,
		Size:       int64(len(content)),
		Checksum:   checksum,
		CreatedBy:  userID,
	}
	if err := s.db.Create(&version).Error; err != nil {
		return nil, err
	}

	for i, chunk := range chunks {
		fc := models.FileChunk{
			FileVersionID: version.ID,
			ChunkHash:     chunk.Hash,
			Position:      i,
			Size:          chunk.Size,
		}
		if err := s.db.Create(&fc).Error; err != nil {
			return nil, err
		}
	}

	item.Size = int64(len(content))
	item.Checksum = checksum
	item.VersionCount++
	item.UpdatedBy = userID
	if err := s.db.Save(&item).Error; err != nil {
		return nil, err
	}

	return item, nil
}

// isPathIgnored checks whether a path matches workspace .gitignore rules.
func (s *FileService) isPathIgnored(workspaceID uuid.UUID, itemPath string) (bool, error) {
	var gitignores []models.FileItem
	err := s.db.Where("workspace_id = ? AND name = ? AND type = ?", workspaceID, ".gitignore", models.ItemTypeFile).Find(&gitignores).Error
	if err != nil {
		return false, err
	}

	for _, gi := range gitignores {
		version, err := s.GetLatestVersion(gi.ID)
		if err != nil {
			continue
		}
		var buf bytes.Buffer
		if err := s.downloadVersion(context.Background(), version, &buf); err != nil {
			continue
		}
		ig := ignore.CompileIgnoreLines(strings.Split(buf.String(), "\n")...)
		if ig.MatchesPath(itemPath) {
			return true, nil
		}
	}

	return false, nil
}

func (s *FileService) hashBytes(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

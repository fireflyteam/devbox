package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents an account in the system.
type User struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"not null" json:"-"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Organization represents a team or personal account container.
type Organization struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	Slug      string    `gorm:"uniqueIndex;not null" json:"slug"`
	OwnerID   uuid.UUID `gorm:"type:uuid;not null" json:"owner_id"`
	Owner     User      `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Membership links users to organizations with a role.
type Membership struct {
	ID             uuid.UUID    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID         uuid.UUID    `gorm:"type:uuid;not null" json:"user_id"`
	OrganizationID uuid.UUID    `gorm:"type:uuid;not null" json:"organization_id"`
	Role           string       `gorm:"not null;default:'editor'" json:"role"` // owner, admin, editor, viewer
	User           User         `json:"user,omitempty"`
	Organization   Organization `json:"organization,omitempty"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

// Workspace is a project or folder root inside an organization.
type Workspace struct {
	ID             uuid.UUID    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	OrganizationID uuid.UUID    `gorm:"type:uuid;not null" json:"organization_id"`
	Name           string       `gorm:"not null" json:"name"`
	RootPath       string       `gorm:"not null" json:"root_path"`
	Organization   Organization `json:"organization,omitempty"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

// ItemType distinguishes files from folders.
type ItemType string

const (
	ItemTypeFolder ItemType = "folder"
	ItemTypeFile   ItemType = "file"
)

// FileItem represents a file or folder in a workspace.
type FileItem struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	WorkspaceID  uuid.UUID      `gorm:"type:uuid;not null" json:"workspace_id"`
	ParentID     *uuid.UUID     `gorm:"type:uuid" json:"parent_id,omitempty"`
	Type         ItemType       `gorm:"not null" json:"type"`
	Name         string         `gorm:"not null" json:"name"`
	Path         string         `gorm:"not null;index" json:"path"` // normalized full path
	Size         int64          `json:"size"`
	MimeType     string         `json:"mime_type"`
	Checksum     string         `json:"checksum"`
	VersionCount int            `gorm:"default:0" json:"version_count"`
	CreatedBy    uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	UpdatedBy    uuid.UUID      `gorm:"type:uuid;not null" json:"updated_by"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	Workspace Workspace  `json:"workspace,omitempty"`
	Parent    *FileItem  `json:"parent,omitempty"`
	Children  []FileItem `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

// FileVersion stores immutable snapshots of file content.
type FileVersion struct {
	ID                   uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FileItemID           uuid.UUID  `gorm:"type:uuid;not null" json:"file_item_id"`
	Version              int        `gorm:"not null" json:"version"`
	Size                 int64      `json:"size"`
	Checksum             string     `json:"checksum"`
	StorageKey           string     `json:"storage_key,omitempty"`
	MergeBaseVersionID   *uuid.UUID `gorm:"type:uuid" json:"merge_base_version_id,omitempty"`
	MergeLocalVersionID  *uuid.UUID `gorm:"type:uuid" json:"merge_local_version_id,omitempty"`
	MergeRemoteVersionID *uuid.UUID `gorm:"type:uuid" json:"merge_remote_version_id,omitempty"`
	CreatedBy            uuid.UUID  `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt            time.Time  `json:"created_at"`

	Chunks []FileChunk `gorm:"foreignKey:FileVersionID;order:position" json:"chunks,omitempty"`
}

// Chunk is a content-addressed block stored in object storage.
type Chunk struct {
	Hash        string    `gorm:"primary_key" json:"hash"`
	Size        int64     `json:"size"`
	Compression string    `gorm:"default:''" json:"compression"`
	CreatedAt   time.Time `json:"created_at"`
}

// FileChunk links a file version to its chunks in order.
type FileChunk struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FileVersionID uuid.UUID `gorm:"type:uuid;not null;index" json:"file_version_id"`
	ChunkHash     string    `gorm:"not null" json:"chunk_hash"`
	Position      int       `gorm:"not null" json:"position"`
	Size          int64     `json:"size"`
}

// ShareLink allows public access to a file or folder.
type ShareLink struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FileItemID  uuid.UUID      `gorm:"type:uuid;not null;index" json:"file_item_id"`
	Token       string         `gorm:"uniqueIndex;not null" json:"token"`
	Permission  string         `gorm:"not null;default:'read'" json:"permission"` // read, edit
	ExpiresAt   *time.Time     `json:"expires_at,omitempty"`
	CreatedBy   uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// Comment is a user comment attached to a file or line range.
type Comment struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	FileItemID  uuid.UUID      `gorm:"type:uuid;not null" json:"file_item_id"`
	VersionID   *uuid.UUID     `gorm:"type:uuid" json:"version_id,omitempty"`
	AuthorID    uuid.UUID      `gorm:"type:uuid;not null" json:"author_id"`
	Content     string         `gorm:"not null" json:"content"`
	LineStart   *int           `json:"line_start,omitempty"`
	LineEnd     *int           `json:"line_end,omitempty"`
	Status      string         `gorm:"default:'open'" json:"status"` // open, resolved
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Author User `json:"author,omitempty"`
}

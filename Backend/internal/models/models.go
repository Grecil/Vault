package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

type User struct {
	ID           string    `json:"id" gorm:"primaryKey;type:varchar(255)"` // Clerk user id
	Role         string    `json:"role" gorm:"type:varchar(20);not null;default:user"`
	StorageQuota int64     `json:"storage_quota" gorm:"not null"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"-"`
}

// FileHash is one stored object. Files with the same content share it.
type FileHash struct {
	Hash      string `gorm:"primaryKey;type:varchar(64)"` // SHA-256, hex
	Size      int64  `gorm:"not null"`
	MinIOKey  string `gorm:"type:varchar(255);not null"`
	CreatedAt time.Time
}

// UserFile is a user's named reference to a FileHash. DeletedAt means it is in the trash.
type UserFile struct {
	ID         uuid.UUID      `gorm:"type:uuid;primaryKey"`
	UserID     string         `gorm:"type:varchar(255);not null;index:idx_user_files_listing,priority:1"`
	FileHash   string         `gorm:"type:varchar(64);not null;index"`
	Filename   string         `gorm:"type:varchar(255);not null"`
	Folder     string         `gorm:"type:varchar(100);not null;default:''"`
	MimeType   string         `gorm:"type:varchar(255);not null;default:''"`
	UploadedAt time.Time      `gorm:"not null;autoCreateTime;index:idx_user_files_listing,priority:2"`
	DeletedAt  gorm.DeletedAt `gorm:"index"`

	User  User       `gorm:"foreignKey:UserID"`
	Blob  FileHash   `gorm:"foreignKey:FileHash"`
	Share *ShareLink `gorm:"foreignKey:UserFileID"`
}

type ShareLink struct {
	ID           string    `gorm:"primaryKey;type:varchar(32)"`
	UserFileID   uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uq_share_links_file"`
	PasswordHash string    `gorm:"type:varchar(72);not null;default:''"`
	ExpiresAt    *time.Time
	MaxDownloads *int
	Downloads    int `gorm:"not null;default:0"`
	CreatedAt    time.Time
}

// Upload is a file on its way in. Until it expires it also reserves its size against the quota.
type Upload struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    string    `gorm:"type:varchar(255);not null;index"`
	FileHash  string    `gorm:"type:varchar(64);not null"`
	Size      int64     `gorm:"not null"`
	Filename  string    `gorm:"type:varchar(255);not null"`
	Folder    string    `gorm:"type:varchar(100);not null;default:''"`
	MimeType  string    `gorm:"type:varchar(255);not null;default:''"`
	ExpiresAt time.Time `gorm:"not null;index"`
}

package services

import (
	"context"
	"crypto/rand"
	"errors"
	"time"

	"filevault-backend/internal/apperr"
	"filevault-backend/internal/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Share struct {
	ID           string     `json:"id"`
	HasPassword  bool       `json:"has_password"`
	ExpiresAt    *time.Time `json:"expires_at"`
	MaxDownloads *int       `json:"max_downloads"`
	Downloads    int        `json:"downloads"`
}

func toShare(l models.ShareLink) *Share {
	return &Share{l.ID, l.PasswordHash != "", l.ExpiresAt, l.MaxDownloads, l.Downloads}
}

// ShareSettings replaces the settings of a link, except that a nil Password keeps the current
// one and an empty Password removes it.
type ShareSettings struct {
	Password     *string    `json:"password"`
	ExpiresAt    *time.Time `json:"expires_at"`
	MaxDownloads *int       `json:"max_downloads"`
}

// Share creates the file's link or changes its settings. The link itself stays the same.
func (s *FileService) Share(ctx context.Context, userID string, fileID uuid.UUID, in ShareSettings) (*Share, error) {
	if in.ExpiresAt != nil && in.ExpiresAt.Before(time.Now()) {
		return nil, apperr.Invalid("The expiry date must be in the future")
	}
	if in.MaxDownloads != nil && *in.MaxDownloads < 1 {
		return nil, apperr.Invalid("The download limit must be at least 1")
	}
	db := s.db.WithContext(ctx)
	if _, err := findOwned(db, userID, fileID); err != nil {
		return nil, err
	}
	link := models.ShareLink{ID: rand.Text(), UserFileID: fileID, ExpiresAt: in.ExpiresAt, MaxDownloads: in.MaxDownloads}
	update := []string{"expires_at", "max_downloads"}
	if in.Password != nil {
		update = append(update, "password_hash")
		if *in.Password != "" {
			hash, err := bcrypt.GenerateFromPassword([]byte(*in.Password), bcrypt.DefaultCost)
			if err != nil {
				return nil, apperr.Invalid("The password is too long")
			}
			link.PasswordHash = string(hash)
		}
	}
	err := db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_file_id"}}, DoUpdates: clause.AssignmentColumns(update),
	}, clause.Returning{}).Create(&link).Error
	return toShare(link), err
}

func (s *FileService) Unshare(ctx context.Context, userID string, fileID uuid.UUID) error {
	return found(s.db.WithContext(ctx).Delete(&models.ShareLink{},
		"user_file_id = (SELECT id FROM user_files WHERE id = ? AND user_id = ?)", fileID, userID))
}

type PublicShare struct {
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	MimeType    string `json:"mime_type"`
	HasPassword bool   `json:"has_password"`
}

func (s *FileService) PublicShare(ctx context.Context, id string) (*PublicShare, error) {
	link, file, err := s.openShare(ctx, id)
	if err != nil {
		return nil, err
	}
	return &PublicShare{file.Filename, file.Blob.Size, file.MimeType, link.PasswordHash != ""}, nil
}

func (s *FileService) openShare(ctx context.Context, id string) (link models.ShareLink, file models.UserFile, err error) {
	db := s.db.WithContext(ctx)
	if err = db.First(&link, "id = ?", id).Error; err != nil {
		return
	}
	// Files in the trash are not found here, which is what pauses their links.
	if err = db.Joins("Blob").First(&file, "user_files.id = ?", link.UserFileID).Error; err != nil {
		return
	}
	if (link.ExpiresAt != nil && link.ExpiresAt.Before(time.Now())) || (link.MaxDownloads != nil && link.Downloads >= *link.MaxDownloads) {
		err = apperr.ShareEnded
	}
	return
}

func (s *FileService) DownloadShare(ctx context.Context, id, password string) (string, error) {
	link, file, err := s.openShare(ctx, id)
	if err != nil {
		return "", err
	}
	if link.PasswordHash != "" {
		err := bcrypt.CompareHashAndPassword([]byte(link.PasswordHash), []byte(password))
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return "", apperr.WrongPassword
		}
		if err != nil {
			return "", err
		}
	}
	// The limit is checked and counted in one statement, so simultaneous downloads cannot exceed it.
	counted := s.db.WithContext(ctx).Model(&models.ShareLink{}).
		Where("id = ? AND (max_downloads IS NULL OR downloads < max_downloads)", id).
		Update("downloads", gorm.Expr("downloads + 1"))
	if counted.Error != nil {
		return "", counted.Error
	}
	if counted.RowsAffected == 0 {
		return "", apperr.ShareEnded
	}
	return s.storage.DownloadURL(ctx, file.Blob.MinIOKey, file.Filename, file.MimeType, false, urlTTL)
}

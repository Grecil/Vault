package services

import (
	"context"
	"errors"

	"filevault-backend/internal/apperr"
	"filevault-backend/internal/config"
	"filevault-backend/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserService struct {
	db    *gorm.DB
	files *FileService
	cfg   *config.Config
}

func NewUserService(db *gorm.DB, files *FileService, cfg *config.Config) *UserService {
	return &UserService{db: db, files: files, cfg: cfg}
}

// GetOrCreate returns the user, adding them on their first request. The dashboard sends several
// requests at once, so two of them may try to create the same user.
func (s *UserService) GetOrCreate(ctx context.Context, id string) (*models.User, error) {
	db := s.db.WithContext(ctx)
	var user models.User
	err := db.First(&user, "id = ?", id).Error
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return &user, err
	}
	created := models.User{ID: id, Role: models.RoleUser, StorageQuota: s.cfg.DefaultQuota}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&created).Error; err != nil {
		return nil, err
	}
	return &user, db.First(&user, "id = ?", id).Error
}

type Account struct {
	Role         string           `json:"role"`
	StorageUsed  int64            `json:"storage_used"`
	StorageSaved int64            `json:"storage_saved"` // what copies of the same content would have cost
	StorageQuota int64            `json:"storage_quota"`
	Usage        map[string]int64 `json:"usage"` // storage used per MIME type
	MaxFileSize  int64            `json:"max_file_size"`
	Folders      []string         `json:"folders"`
}

func (s *UserService) Account(ctx context.Context, user *models.User) (*Account, error) {
	db := s.db.WithContext(ctx)
	var types []struct {
		MimeType string
		Size     int64
	}
	if err := db.Raw(`SELECT mime_type, SUM(size) AS size FROM (
		SELECT DISTINCT ON (f.file_hash) f.mime_type, h.size FROM user_files f JOIN file_hashes h ON h.hash = f.file_hash
		WHERE f.user_id = ? ORDER BY f.file_hash, f.uploaded_at) contents GROUP BY mime_type`, user.ID).Scan(&types).Error; err != nil {
		return nil, err
	}
	var used int64
	usage := map[string]int64{}
	for _, t := range types {
		used += t.Size
		usage[t.MimeType] = t.Size
	}
	var total int64
	if err := db.Raw(`SELECT COALESCE(SUM(h.size), 0) FROM user_files f JOIN file_hashes h ON h.hash = f.file_hash
		WHERE f.user_id = ?`, user.ID).Scan(&total).Error; err != nil {
		return nil, err
	}
	folders := []string{}
	if err := db.Model(&models.UserFile{}).Where("user_id = ? AND folder <> ''", user.ID).
		Distinct().Order("folder").Pluck("folder", &folders).Error; err != nil {
		return nil, err
	}
	return &Account{user.Role, used, total - used, user.StorageQuota, usage, s.cfg.MaxFileSize, folders}, nil
}

func (s *UserService) List(ctx context.Context, page int) (users []models.User, total int64, err error) {
	db := s.db.WithContext(ctx)
	if err = db.Model(&models.User{}).Count(&total).Error; err != nil {
		return
	}
	err = db.Order("created_at, id").Offset((page - 1) * pageSize).Limit(pageSize).Find(&users).Error
	return
}

func (s *UserService) Update(ctx context.Context, id string, role *string, quota *int64) error {
	changes := map[string]any{}
	if role != nil {
		if *role != models.RoleUser && *role != models.RoleAdmin {
			return apperr.Invalid("Role must be user or admin")
		}
		changes["role"] = *role
	}
	if quota != nil {
		if *quota <= 0 || *quota > s.cfg.MaxQuota {
			return apperr.Invalid("Quota is out of range")
		}
		changes["storage_quota"] = *quota
	}
	if len(changes) == 0 {
		return apperr.Invalid("Nothing to change")
	}
	return found(s.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Updates(changes))
}

// Delete removes a user with all their files. If they sign in again they start from scratch.
func (s *UserService) Delete(ctx context.Context, id string) error {
	if err := s.files.purgeWhere(ctx, "user_id = ?", id); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&models.Upload{}, "user_id = ?", id).Error; err != nil {
			return err
		}
		return found(tx.Delete(&models.User{}, "id = ?", id))
	})
}

type Stats struct {
	Users       int64 `json:"users"`
	Files       int64 `json:"files"`
	FileBytes   int64 `json:"file_bytes"`   // size of all files as users see them
	StoredBytes int64 `json:"stored_bytes"` // size actually stored
}

func (s *UserService) Stats(ctx context.Context) (stats Stats, err error) {
	err = s.db.WithContext(ctx).Raw(`SELECT
		(SELECT COUNT(*) FROM users) AS users,
		(SELECT COUNT(*) FROM user_files) AS files,
		(SELECT COALESCE(SUM(h.size), 0) FROM user_files f JOIN file_hashes h ON h.hash = f.file_hash) AS file_bytes,
		(SELECT COALESCE(SUM(size), 0) FROM file_hashes) AS stored_bytes`).Scan(&stats).Error
	return
}

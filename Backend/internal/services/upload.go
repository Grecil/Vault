package services

import (
	"context"
	"encoding/hex"
	"errors"
	"log/slog"
	"strings"
	"time"

	"filevault-backend/internal/apperr"
	"filevault-backend/internal/models"
	"filevault-backend/internal/storage"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const uploadTTL = 15 * time.Minute

type NewUpload struct {
	Name     string `json:"name"`
	Folder   string `json:"folder"`
	Size     int64  `json:"size"`
	MimeType string `json:"mime_type"`
	Hash     string `json:"hash"`
}

// UploadTicket holds either the finished file, when the user already has this content, or the
// signed request the browser has to make.
type UploadTicket struct {
	ID      uuid.UUID         `json:"id"`
	File    *File             `json:"file,omitempty"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

func (s *FileService) StartUpload(ctx context.Context, user *models.User, in NewUpload) (*UploadTicket, error) {
	name, err := cleanName(in.Name)
	if err != nil {
		return nil, err
	}
	folder, err := cleanFolder(in.Folder)
	if err != nil {
		return nil, err
	}
	if sum, err := hex.DecodeString(in.Hash); err != nil || len(sum) != 32 {
		return nil, apperr.Invalid("hash must be a SHA-256 in hex")
	}
	if in.Size < 0 {
		return nil, apperr.Invalid("size must not be negative")
	}
	if in.Size > s.cfg.MaxFileSize {
		return nil, apperr.FileTooLarge
	}
	upload := models.Upload{
		ID: uuid.New(), UserID: user.ID, FileHash: strings.ToLower(in.Hash), Size: in.Size,
		Filename: name, Folder: folder, MimeType: cleanMimeType(in.MimeType), ExpiresAt: time.Now().Add(uploadTTL),
	}

	ticket := &UploadTicket{ID: upload.ID}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// One upload at a time per user, or parallel requests could each pass the quota check.
		if err := tx.Clauses(clause.Locking{Strength: "NO KEY UPDATE"}).First(&models.User{}, "id = ?", user.ID).Error; err != nil {
			return err
		}
		if err := lockContent(tx, upload.FileHash); err != nil {
			return err
		}
		// Content can only be reused by someone who already has it. Skipping the upload for
		// everyone would hand a private file to anyone who knows its hash. Version 1 objects were
		// never verified, so they are uploaded again.
		var blob models.FileHash
		err := tx.First(&blob, `hash = ? AND min_io_key LIKE ? AND EXISTS (SELECT 1 FROM user_files
			WHERE file_hash = hash AND user_id = ?)`, upload.FileHash, storage.BlobPrefix+"%", user.ID).Error
		if err == nil {
			ticket.File, err = createFile(tx, upload, blob)
			return err
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		used, err := usedStorage(tx, user.ID)
		if err != nil {
			return err
		}
		var reserved int64
		if err := tx.Model(&models.Upload{}).Where("user_id = ? AND expires_at > now()", user.ID).
			Select("COALESCE(SUM(size), 0)").Scan(&reserved).Error; err != nil {
			return err
		}
		if used+reserved+upload.Size > user.StorageQuota {
			return apperr.QuotaExceeded
		}
		return tx.Create(&upload).Error
	})
	if err != nil || ticket.File != nil {
		return ticket, err
	}
	ticket.URL, ticket.Headers, err = s.storage.UploadURL(ctx, upload.ID.String(), upload.FileHash, upload.Size, uploadTTL)
	return ticket, err
}

// FinishUpload turns an uploaded object into a file. The file takes over the upload's id, so a
// repeated request finds the finished file instead of doing the work twice.
func (s *FileService) FinishUpload(ctx context.Context, userID string, id uuid.UUID) (*File, error) {
	var file *File
	var replaced string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var upload models.Upload
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&upload, "id = ? AND user_id = ? AND expires_at > now()", id, userID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			row, err := findOwned(tx, userID, id)
			if err == nil {
				done := toFile(row)
				file = &done
			}
			return err
		}
		if err != nil {
			return err
		}
		if err := lockContent(tx, upload.FileHash); err != nil {
			return err
		}

		var previous models.FileHash
		if err := tx.Limit(1).Find(&previous, "hash = ?", upload.FileHash).Error; err != nil {
			return err
		}
		key, err := s.storage.Promote(ctx, upload.ID.String(), upload.FileHash)
		if errors.Is(err, storage.ErrNotFound) {
			return apperr.NotUploaded
		}
		if err != nil {
			return err
		}
		// Objects from version 1 have other keys and unverified content, so checked content replaces them.
		if previous.MinIOKey != "" && previous.MinIOKey != key {
			replaced = previous.MinIOKey
		}
		blob := models.FileHash{Hash: upload.FileHash, Size: upload.Size, MinIOKey: key}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&blob).Error; err != nil {
			return err
		}
		if file, err = createFile(tx, upload, blob); err != nil {
			return err
		}
		return tx.Delete(&upload).Error
	})
	if err != nil {
		return nil, err
	}
	s.discard(id.String(), s.storage.DiscardUpload)
	if replaced != "" {
		s.discard(replaced, s.storage.Delete)
	}
	return file, nil
}

func (s *FileService) CancelUpload(ctx context.Context, userID string, id uuid.UUID) error {
	if err := found(s.db.WithContext(ctx).Delete(&models.Upload{}, "id = ? AND user_id = ?", id, userID)); err != nil {
		return err
	}
	s.discard(id.String(), s.storage.DiscardUpload)
	return nil
}

// discard removes an object nobody refers to any more. A failure only costs space, so it is
// logged and not reported to the user.
func (s *FileService) discard(name string, remove func(context.Context, string) error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := remove(ctx, name); err != nil {
		slog.Warn("object left behind", "name", name, "error", err)
	}
}

func createFile(tx *gorm.DB, upload models.Upload, blob models.FileHash) (*File, error) {
	row := models.UserFile{ID: upload.ID, UserID: upload.UserID, FileHash: blob.Hash,
		Filename: upload.Filename, Folder: upload.Folder, MimeType: upload.MimeType}
	if err := tx.Create(&row).Error; err != nil {
		return nil, err
	}
	row.Blob = blob
	file := toFile(row)
	return &file, nil
}

// usedStorage counts each piece of content once, however many copies the user keeps of it.
func usedStorage(tx *gorm.DB, userID string) (used int64, err error) {
	err = tx.Model(&models.FileHash{}).Where("hash IN (SELECT file_hash FROM user_files WHERE user_id = ?)", userID).
		Select("COALESCE(SUM(size), 0)").Scan(&used).Error
	return used, err
}

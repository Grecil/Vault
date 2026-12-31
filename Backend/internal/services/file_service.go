package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"filevault-backend/internal/apperr"
	"filevault-backend/internal/config"
	"filevault-backend/internal/models"
	"filevault-backend/internal/storage"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	urlTTL         = 5 * time.Minute
	trashRetention = 30 * 24 * time.Hour
	pageSize       = 50
)

type FileService struct {
	db      *gorm.DB
	storage *storage.MinIO
	cfg     *config.Config
}

func NewFileService(db *gorm.DB, storage *storage.MinIO, cfg *config.Config) *FileService {
	return &FileService{db: db, storage: storage, cfg: cfg}
}

type File struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	Folder     string     `json:"folder"`
	Size       int64      `json:"size"`
	MimeType   string     `json:"mime_type"`
	UploadedAt time.Time  `json:"uploaded_at"`
	DeletedAt  *time.Time `json:"deleted_at"`
	Share      *Share     `json:"share"`
}

func toFile(f models.UserFile) File {
	out := File{ID: f.ID, Name: f.Filename, Folder: f.Folder, Size: f.Blob.Size, MimeType: f.MimeType, UploadedAt: f.UploadedAt}
	if f.DeletedAt.Valid {
		out.DeletedAt = &f.DeletedAt.Time
	}
	if f.Share != nil {
		out.Share = toShare(*f.Share)
	}
	return out
}

type ListQuery struct {
	View   string // "", "shared" or "trash"
	Search string
	Folder string
	Sort   string // "date", "name" or "size"
	Asc    bool
	Cursor string
}

type FilePage struct {
	Files      []File `json:"files"`
	NextCursor string `json:"next_cursor"`
}

var sorts = map[string]struct {
	column, param string
	value         func(models.UserFile) string
}{
	"date": {"user_files.uploaded_at", "?::timestamptz", func(f models.UserFile) string { return f.UploadedAt.Format(time.RFC3339Nano) }},
	"name": {"lower(user_files.filename)", "lower(?)", func(f models.UserFile) string { return f.Filename }},
	"size": {`"Blob".size`, "?::bigint", func(f models.UserFile) string { return fmt.Sprint(f.Blob.Size) }},
}

// List pages by keyset: the cursor holds the last row's sort value and id, so deep pages stay
// cheap and rows added in the meantime do not shift the result.
func (s *FileService) List(ctx context.Context, userID string, q ListQuery) (*FilePage, error) {
	sort, ok := sorts[q.Sort]
	if !ok {
		return nil, apperr.Invalid("Unknown sort")
	}
	order, compare := "DESC", "<"
	if q.Asc {
		order, compare = "ASC", ">"
	}

	db := s.db.WithContext(ctx).Joins("Blob").Preload("Share").Where("user_files.user_id = ?", userID)
	switch q.View {
	case "":
	case "shared":
		db = db.Where("EXISTS (SELECT 1 FROM share_links WHERE user_file_id = user_files.id)")
	case "trash":
		db = db.Unscoped().Where("user_files.deleted_at IS NOT NULL")
	default:
		return nil, apperr.Invalid("Unknown view")
	}
	if q.Folder != "" {
		db = db.Where("user_files.folder = ?", q.Folder)
	}
	if q.Search != "" {
		escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q.Search)
		db = db.Where("user_files.filename ILIKE ?", "%"+escaped+"%")
	}
	if q.Cursor != "" {
		var last [2]string
		raw, err := base64.RawURLEncoding.DecodeString(q.Cursor)
		if err != nil || json.Unmarshal(raw, &last) != nil || uuid.Validate(last[1]) != nil {
			return nil, apperr.Invalid("Invalid cursor")
		}
		db = db.Where(fmt.Sprintf("(%s, user_files.id) %s (%s, ?)", sort.column, compare, sort.param), last[0], last[1])
	}

	var rows []models.UserFile
	err := db.Order(fmt.Sprintf("%s %s, user_files.id %s", sort.column, order, order)).Limit(pageSize + 1).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	page := &FilePage{Files: []File{}}
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		last := rows[pageSize-1]
		raw, _ := json.Marshal([2]string{sort.value(last), last.ID.String()})
		page.NextCursor = base64.RawURLEncoding.EncodeToString(raw)
	}
	for _, row := range rows {
		page.Files = append(page.Files, toFile(row))
	}
	return page, nil
}

func findOwned(db *gorm.DB, userID string, id uuid.UUID) (models.UserFile, error) {
	var file models.UserFile
	err := db.Joins("Blob").Preload("Share").First(&file, "user_files.id = ? AND user_files.user_id = ?", id, userID).Error
	return file, err
}

// Update renames and moves a file. A nil field stays as it is.
func (s *FileService) Update(ctx context.Context, userID string, id uuid.UUID, name, folder *string) (*File, error) {
	changes := map[string]any{}
	if name != nil {
		clean, err := cleanName(*name)
		if err != nil {
			return nil, err
		}
		changes["filename"] = clean
	}
	if folder != nil {
		clean, err := cleanFolder(*folder)
		if err != nil {
			return nil, err
		}
		changes["folder"] = clean
	}
	db := s.db.WithContext(ctx)
	if len(changes) > 0 {
		if err := db.Model(&models.UserFile{}).Where("id = ? AND user_id = ?", id, userID).Updates(changes).Error; err != nil {
			return nil, err
		}
	}
	row, err := findOwned(db, userID, id)
	if err != nil {
		return nil, err
	}
	file := toFile(row)
	return &file, nil
}

// inlineTypes may open in the browser. Everything else, notably HTML and SVG, can carry scripts
// and is only ever sent as a download.
var inlineTypes = map[string]bool{
	"image/png": true, "image/jpeg": true, "image/gif": true, "image/webp": true, "image/avif": true,
	"application/pdf": true, "text/plain": true,
	"audio/mpeg": true, "audio/wav": true, "audio/ogg": true, "audio/mp4": true,
	"video/mp4": true, "video/webm": true, "video/ogg": true,
}

func (s *FileService) DownloadURL(ctx context.Context, userID string, id uuid.UUID, inline bool) (string, error) {
	file, err := findOwned(s.db.WithContext(ctx), userID, id)
	if err != nil {
		return "", err
	}
	mimeType := file.MimeType
	if strings.HasPrefix(mimeType, "text/") {
		mimeType += "; charset=utf-8" // browsers assume another encoding without it
	}
	return s.storage.DownloadURL(ctx, file.Blob.MinIOKey, file.Filename, mimeType, inline && inlineTypes[file.MimeType], urlTTL)
}

// Trash hides a file and pauses its share link. Restore brings both back.
func (s *FileService) Trash(ctx context.Context, userID string, id uuid.UUID) error {
	return found(s.db.WithContext(ctx).Delete(&models.UserFile{}, "id = ? AND user_id = ?", id, userID))
}

func (s *FileService) Restore(ctx context.Context, userID string, id uuid.UUID) error {
	return found(s.db.WithContext(ctx).Unscoped().Model(&models.UserFile{}).
		Where("id = ? AND user_id = ?", id, userID).Update("deleted_at", nil))
}

// Delete removes one file from the trash for good.
func (s *FileService) Delete(ctx context.Context, userID string, id uuid.UUID) error {
	var file models.UserFile
	err := s.db.WithContext(ctx).Unscoped().First(&file, "id = ? AND user_id = ? AND deleted_at IS NOT NULL", id, userID).Error
	if err != nil {
		return err
	}
	return s.purge(ctx, file)
}

func (s *FileService) EmptyTrash(ctx context.Context, userID string) error {
	return s.purgeWhere(ctx, "user_id = ? AND deleted_at IS NOT NULL", userID)
}

func (s *FileService) purgeWhere(ctx context.Context, where string, args ...any) error {
	var files []models.UserFile
	if err := s.db.WithContext(ctx).Unscoped().Where(where, args...).Find(&files).Error; err != nil {
		return err
	}
	for _, file := range files {
		if err := s.purge(ctx, file); err != nil {
			return err
		}
	}
	return nil
}

// purge deletes a file and, when it was the last reference, the stored object. The object goes
// before the commit on purpose: if the commit then fails, the file is still listed and deleting
// it again works, whereas the other order could lose track of an object.
func (s *FileService) purge(ctx context.Context, file models.UserFile) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockContent(tx, file.FileHash); err != nil {
			return err
		}
		if err := tx.Delete(&models.ShareLink{}, "user_file_id = ?", file.ID).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Delete(&models.UserFile{}, "id = ?", file.ID).Error; err != nil {
			return err
		}
		var blob models.FileHash
		err := tx.First(&blob, "hash = ? AND NOT EXISTS (SELECT 1 FROM user_files WHERE file_hash = hash)", file.FileHash).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil // still in use
		}
		if err != nil {
			return err
		}
		if err := tx.Delete(&blob).Error; err != nil {
			return err
		}
		return s.storage.Delete(ctx, blob.MinIOKey)
	})
}

// Sweep drops expired upload reservations and files that have been in the trash for too long.
func (s *FileService) Sweep(ctx context.Context) error {
	return errors.Join(
		s.db.WithContext(ctx).Delete(&models.Upload{}, "expires_at < now()").Error,
		s.purgeWhere(ctx, "deleted_at < ?", time.Now().Add(-trashRetention)),
	)
}

func (s *FileService) RunSweeper(ctx context.Context) {
	for ticker := time.NewTicker(time.Hour); ; {
		if err := s.Sweep(ctx); err != nil && ctx.Err() == nil {
			slog.Error("sweep failed", "error", err)
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}

// lockContent makes everything that adds or removes references to one piece of content take
// turns until the transaction ends. A row lock would not do: the row may not exist yet.
func lockContent(tx *gorm.DB, hash string) error {
	return tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", hash).Error
}

func found(result *gorm.DB) error {
	if result.Error == nil && result.RowsAffected == 0 {
		return apperr.NotFound
	}
	return result.Error
}

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 255 || strings.ContainsFunc(name, unicode.IsControl) {
		return "", apperr.Invalid("File names need 1 to 255 characters")
	}
	return name, nil
}

func cleanFolder(folder string) (string, error) {
	folder = strings.TrimSpace(folder)
	if utf8.RuneCountInString(folder) > 100 || strings.ContainsFunc(folder, unicode.IsControl) {
		return "", apperr.Invalid("Folder names can have up to 100 characters")
	}
	return folder, nil
}

func cleanMimeType(value string) string {
	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil || len(mediaType) > 255 {
		return "application/octet-stream"
	}
	return mediaType
}

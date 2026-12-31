package database

import (
	"fmt"
	"time"

	"filevault-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(url string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{
		Logger:  logger.Default.LogMode(logger.Error),
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	pool.SetMaxIdleConns(10)
	pool.SetMaxOpenConns(30)
	pool.SetConnMaxLifetime(time.Hour)

	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	return db, nil
}

func migrate(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// Instances that start together migrate one after the other.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(1)").Error; err != nil {
			return err
		}
		// Version 1 soft-deleted share links and kept a separate public flag. Links that were
		// switched off must be gone before the code stops looking at those columns.
		v1 := tx.Migrator().HasTable("share_links") && tx.Migrator().HasColumn(&models.ShareLink{}, "deleted_at")
		if v1 {
			if err := tx.Exec(`DELETE FROM share_links s USING user_files f WHERE f.id = s.user_file_id
				AND (s.deleted_at IS NOT NULL OR NOT f.is_public
				OR s.id > (SELECT min(o.id) FROM share_links o WHERE o.user_file_id = s.user_file_id AND o.deleted_at IS NULL))`).Error; err != nil {
				return err
			}
		}
		if err := tx.AutoMigrate(&models.User{}, &models.FileHash{}, &models.UserFile{}, &models.ShareLink{}, &models.Upload{}); err != nil {
			return err
		}
		// Version 1 ids had 8 characters, and AutoMigrate never resizes a primary key.
		if err := tx.Exec("ALTER TABLE share_links ALTER COLUMN id TYPE varchar(32)").Error; err != nil {
			return err
		}
		if !v1 {
			return nil
		}
		for _, sql := range []string{
			"UPDATE share_links s SET downloads = f.download_count FROM user_files f WHERE f.id = s.user_file_id",
			"UPDATE user_files f SET mime_type = h.mime_type FROM file_hashes h WHERE h.hash = f.file_hash AND h.mime_type IS NOT NULL",
			"ALTER TABLE share_links DROP COLUMN deleted_at",
		} {
			if err := tx.Exec(sql).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

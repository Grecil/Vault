package database

import (
	"crypto/rand"
	"testing"

	"filevault-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const server = "postgres://filevault_user:filevault_password@localhost:5432/"

// The tables as version 1 created them.
const v1 = `
CREATE TABLE file_hashes (hash varchar(64) PRIMARY KEY, size bigint, mime_type varchar(255), reference_count bigint DEFAULT 0,
	min_io_key varchar(255), created_at timestamptz, updated_at timestamptz);
CREATE TABLE users (id varchar(255) PRIMARY KEY, role varchar(20) DEFAULT 'user', storage_quota bigint DEFAULT 10485760,
	storage_used bigint DEFAULT 0, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz);
CREATE TABLE user_files (id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id varchar(255) NOT NULL, file_hash varchar(64) NOT NULL,
	filename varchar(255) NOT NULL, is_public boolean DEFAULT false, download_count bigint DEFAULT 0, uploaded_at timestamptz,
	updated_at timestamptz, deleted_at timestamptz,
	CONSTRAINT fk_file_hashes_user_files FOREIGN KEY (file_hash) REFERENCES file_hashes(hash),
	CONSTRAINT fk_users_user_files FOREIGN KEY (user_id) REFERENCES users(id));
CREATE TABLE share_links (id varchar(8) PRIMARY KEY, user_file_id uuid NOT NULL, created_at timestamptz, updated_at timestamptz,
	deleted_at timestamptz, CONSTRAINT fk_share_links_user_file FOREIGN KEY (user_file_id) REFERENCES user_files(id));
CREATE INDEX idx_share_links_user_file_id ON share_links (user_file_id);

INSERT INTO users (id) VALUES ('u');
INSERT INTO file_hashes (hash, size, mime_type, min_io_key) VALUES ('h', 5, 'text/plain', 'uploads/u/1');
INSERT INTO user_files (id, user_id, file_hash, filename, is_public, download_count, uploaded_at) VALUES
	('00000000-0000-0000-0000-000000000001', 'u', 'h', 'public', true, 7, now()),
	('00000000-0000-0000-0000-000000000002', 'u', 'h', 'private again', false, 0, now());
INSERT INTO share_links (id, user_file_id, deleted_at) VALUES
	('active', '00000000-0000-0000-0000-000000000001', NULL),
	('second', '00000000-0000-0000-0000-000000000001', NULL),
	('revoked', '00000000-0000-0000-0000-000000000001', now()),
	('hidden', '00000000-0000-0000-0000-000000000002', NULL);`

func TestMigrationFromVersion1(t *testing.T) {
	open := func(name string) *gorm.DB {
		db, err := gorm.Open(postgres.Open(server+name+"?sslmode=disable"), &gorm.Config{})
		if err != nil {
			t.Fatal(err)
		}
		return db
	}
	run := func(db *gorm.DB, sql string) {
		if err := db.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	admin := open("postgres")
	run(admin, "DROP DATABASE IF EXISTS filevault_v1_test WITH (FORCE)")
	run(admin, "CREATE DATABASE filevault_v1_test")
	pool, _ := open("filevault_v1_test").DB()
	if _, err := pool.Exec(v1); err != nil {
		t.Fatal(err)
	}

	for range 2 { // the second start must change nothing
		db, err := Connect(server + "filevault_v1_test?sslmode=disable")
		if err != nil {
			t.Fatal(err)
		}
		var links []models.ShareLink
		db.Find(&links)
		if len(links) != 1 || links[0].ID != "active" || links[0].Downloads != 7 {
			t.Fatalf("links: %+v", links)
		}
		var file models.UserFile
		if err := db.Joins("Blob").Preload("Share").First(&file, "filename = 'public'").Error; err != nil {
			t.Fatal(err)
		}
		if file.MimeType != "text/plain" || file.Blob.MinIOKey != "uploads/u/1" || file.Share == nil {
			t.Fatalf("file: %+v", file)
		}
		if err := db.Create(&models.User{ID: t.Name(), Role: "user", StorageQuota: 1}).Error; err != nil {
			t.Fatal(err)
		}
		db.Delete(&models.User{}, "id = ?", t.Name())
		// Version 1 ids had 8 characters, new ones have 26.
		link := models.ShareLink{ID: rand.Text(), UserFileID: uuid.MustParse("00000000-0000-0000-0000-000000000002")}
		if err := db.Create(&link).Error; err != nil {
			t.Fatal(err)
		}
		db.Delete(&link)
	}
}

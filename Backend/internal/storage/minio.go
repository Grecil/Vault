package storage

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"filevault-backend/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/minio/minio-go/v7/pkg/lifecycle"
)

var ErrNotFound = errors.New("object not found")

const (
	stagingPrefix = "staging/" // unfinished uploads, which the bucket deletes by itself
	BlobPrefix    = "blobs/"   // verified content, named by its hash
)

type MinIO struct {
	client *minio.Client // talks to storage
	signer *minio.Client // signs URLs for the address browsers use
	bucket string
}

func New(ctx context.Context, cfg *config.Config) (*MinIO, error) {
	client, err := connect(cfg.MinIOEndpoint, cfg)
	if err != nil {
		return nil, err
	}
	signer, err := connect(cfg.MinIOPublicURL, cfg)
	if err != nil {
		return nil, err
	}
	m := &MinIO{client: client, signer: signer, bucket: cfg.MinIOBucket}
	return m, m.setUpBucket(ctx)
}

func connect(address string, cfg *config.Config) (*minio.Client, error) {
	u, err := url.Parse(address)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid storage address %q", address)
	}
	return minio.New(u.Host, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinIOAccessKey, cfg.MinIOSecretKey, ""),
		Secure: u.Scheme == "https",
		Region: "us-east-1", // a fixed region lets URLs be signed without a network call
	})
}

func (m *MinIO) setUpBucket(ctx context.Context) error {
	exists, err := m.client.BucketExists(ctx, m.bucket)
	if err != nil {
		return fmt.Errorf("reach storage: %w", err)
	}
	if !exists {
		if err := m.client.MakeBucket(ctx, m.bucket, minio.MakeBucketOptions{}); err != nil {
			return fmt.Errorf("create bucket: %w", err)
		}
	}
	// Every download goes through a signed URL, so nothing in the bucket is public.
	if err := m.client.SetBucketPolicy(ctx, m.bucket, ""); err != nil {
		return fmt.Errorf("clear bucket policy: %w", err)
	}
	rules := lifecycle.NewConfiguration()
	rules.Rules = []lifecycle.Rule{{
		ID:         "expire-staging",
		Status:     "Enabled",
		RuleFilter: lifecycle.Filter{Prefix: stagingPrefix},
		Expiration: lifecycle.Expiration{Days: 1},
	}}
	if err := m.client.SetBucketLifecycle(ctx, m.bucket, rules); err != nil {
		return fmt.Errorf("set bucket lifecycle: %w", err)
	}
	return nil
}

func (m *MinIO) Ping(ctx context.Context) error {
	_, err := m.client.BucketExists(ctx, m.bucket)
	return err
}

// UploadURL signs a PUT for one exact piece of content. The checksum and length are part of the
// signature, so storage itself rejects any other bytes.
func (m *MinIO) UploadURL(ctx context.Context, uploadID, hash string, size int64, ttl time.Duration) (string, map[string]string, error) {
	sum, err := hex.DecodeString(hash)
	if err != nil {
		return "", nil, err
	}
	checksum := base64.StdEncoding.EncodeToString(sum)
	signed := http.Header{}
	signed.Set("X-Amz-Checksum-Sha256", checksum)
	signed.Set("Content-Length", strconv.FormatInt(size, 10))
	u, err := m.signer.PresignHeader(ctx, http.MethodPut, m.bucket, stagingPrefix+uploadID, ttl, nil, signed)
	if err != nil {
		return "", nil, err
	}
	return u.String(), map[string]string{"x-amz-checksum-sha256": checksum}, nil
}

// Promote copies a finished upload to its permanent, content-addressed key and returns that key.
func (m *MinIO) Promote(ctx context.Context, uploadID, hash string) (string, error) {
	key := BlobPrefix + hash
	_, err := m.client.CopyObject(ctx,
		minio.CopyDestOptions{Bucket: m.bucket, Object: key},
		minio.CopySrcOptions{Bucket: m.bucket, Object: stagingPrefix + uploadID})
	if minio.ToErrorResponse(err).Code == "NoSuchKey" {
		return "", ErrNotFound
	}
	return key, err
}

func (m *MinIO) DiscardUpload(ctx context.Context, uploadID string) error {
	return m.Delete(ctx, stagingPrefix+uploadID)
}

func (m *MinIO) Delete(ctx context.Context, key string) error {
	return m.client.RemoveObject(ctx, m.bucket, key, minio.RemoveObjectOptions{})
}

// DownloadURL signs a GET that serves the object under the user's own file name and type.
func (m *MinIO) DownloadURL(ctx context.Context, key, filename, mimeType string, inline bool, ttl time.Duration) (string, error) {
	disposition := "attachment"
	if inline {
		disposition = "inline"
	}
	query := url.Values{}
	query.Set("response-content-disposition", mime.FormatMediaType(disposition, map[string]string{"filename": filename}))
	query.Set("response-content-type", mimeType)
	u, err := m.signer.PresignedGetObject(ctx, m.bucket, key, ttl, query)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

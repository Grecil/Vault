package handlers

// These tests drive the real router against real Postgres and MinIO. Only token verification is
// replaced: the X-User header names the user. Start both services with
// "docker compose up -d postgres minio".

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"filevault-backend/internal/config"
	"filevault-backend/internal/database"
	"filevault-backend/internal/models"
	"filevault-backend/internal/services"
	"filevault-backend/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"gorm.io/gorm"
)

const testBucket = "filevault-test"

var (
	router  http.Handler
	db      *gorm.DB
	files   *services.FileService
	cfg     *config.Config
	objects *minio.Client
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard
	os.Setenv("CLERK_SECRET_KEY", "unused")
	os.Setenv("CLIENT_IP_HEADER", "X-Real-IP")
	os.Setenv("MINIO_BUCKET", testBucket)
	os.Setenv("RATE_LIMIT_PER_SECOND", "1000")
	os.Setenv("RATE_LIMIT_BURST_SIZE", "1000")
	os.Setenv("DATABASE_URL", testDatabase("filevault_test"))

	var err error
	cfg, err = config.Load()
	must(err)
	db, err = database.Connect(cfg.DatabaseURL)
	must(err)
	store, err := storage.New(context.Background(), cfg)
	must(err)
	objects, err = minio.New("localhost:9000", &minio.Options{Creds: credentials.NewStaticV4(cfg.MinIOAccessKey, cfg.MinIOSecretKey, "")})
	must(err)
	files = services.NewFileService(db, store, cfg)
	users := services.NewUserService(db, files, cfg)
	router, err = NewRouter(cfg, db, store, files, users, func(r *http.Request) string { return r.Header.Get("X-User") })
	must(err)
	os.Exit(m.Run())
}

// testDatabase creates an empty database next to the development one and returns its address.
func testDatabase(name string) string {
	const server = "postgres://filevault_user:filevault_password@localhost:5432/"
	admin, err := database.Connect(server + "postgres?sslmode=disable")
	must(err)
	must(admin.Exec("DROP DATABASE IF EXISTS " + name + " WITH (FORCE)").Error)
	must(admin.Exec("CREATE DATABASE " + name).Error)
	return server + name + "?sslmode=disable"
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

type object = map[string]any

func send(user, method, path string, body any, headers ...string) (int, object) {
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	r := httptest.NewRequest(method, path, reader)
	r.Header.Set("X-User", user)
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	var out object
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func call(t *testing.T, want int, user, method, path string, body any) object {
	t.Helper()
	status, out := send(user, method, "/api/v1"+path, body)
	if status != want {
		t.Fatalf("%s %s: got %d %v, want %d", method, path, status, out, want)
	}
	return out
}

func newUser() string { return "user_" + uuid.NewString() }

func hash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func start(t *testing.T, user, name, content string) object {
	t.Helper()
	return call(t, 200, user, "POST", "/uploads", object{"name": name, "size": len(content), "mime_type": "text/plain", "hash": hash(content)})
}

func put(ticket object, content string) int {
	r, _ := http.NewRequest("PUT", ticket["url"].(string), strings.NewReader(content))
	for k, v := range ticket["headers"].(object) {
		r.Header.Set(k, v.(string))
	}
	res, err := http.DefaultClient.Do(r)
	must(err)
	res.Body.Close()
	return res.StatusCode
}

// upload does what the browser does and returns the file's id.
func upload(t *testing.T, user, name, content string) string {
	t.Helper()
	ticket := start(t, user, name, content)
	id := ticket["id"].(string)
	if ticket["file"] != nil {
		return id
	}
	if status := put(ticket, content); status != 200 {
		t.Fatalf("storage answered %d", status)
	}
	call(t, 200, user, "POST", "/uploads/"+id+"/complete", nil)
	return id
}

func fetch(address string) (int, string, http.Header) {
	res, err := http.Get(address)
	must(err)
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(body), res.Header
}

func expectContent(t *testing.T, user, id, want string) http.Header {
	t.Helper()
	status, got, header := fetch(call(t, 200, user, "GET", "/files/"+id+"/download", nil)["url"].(string))
	if status != 200 || got != want {
		t.Fatalf("download: got %d %q, want %q", status, got, want)
	}
	return header
}

func stored(content string) bool {
	_, err := objects.StatObject(context.Background(), testBucket, storage.BlobPrefix+hash(content), minio.StatObjectOptions{})
	return err == nil
}

func parallel(n int, do func(i int)) {
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { do(i) })
	}
	wg.Wait()
}

func TestUploadAndDownload(t *testing.T) {
	user, content := newUser(), uuid.NewString()
	id := upload(t, user, `réport "final", v2.txt`, content)
	header := expectContent(t, user, id, content)
	if got := header.Get("Content-Disposition"); got != "attachment; filename*=utf-8''r%C3%A9port%20%22final%22%2C%20v2.txt" {
		t.Errorf("Content-Disposition: %s", got)
	}
	upload(t, user, "empty.txt", "")
}

func TestStorageRejectsOtherContent(t *testing.T) {
	user, content := newUser(), uuid.NewString()
	ticket := start(t, user, "a.txt", content)
	if put(ticket, uuid.NewString()) == 200 || put(ticket, content+"more") == 200 {
		t.Error("storage accepted content that does not match the hash")
	}
	call(t, 409, user, "POST", "/uploads/"+ticket["id"].(string)+"/complete", nil)
}

func TestKnowingAHashGivesNoAccess(t *testing.T) {
	owner, other, content := newUser(), newUser(), uuid.NewString()
	id := upload(t, owner, "secret.txt", content)
	ticket := start(t, other, "mine.txt", content)
	if ticket["file"] != nil {
		t.Fatal("got a file without uploading its content")
	}
	call(t, 409, other, "POST", "/uploads/"+ticket["id"].(string)+"/complete", nil)
	call(t, 404, other, "POST", "/uploads/"+start(t, owner, "x", uuid.NewString())["id"].(string)+"/complete", nil)
	call(t, 404, other, "GET", "/files/"+id+"/download", nil)
	call(t, 404, other, "PATCH", "/files/"+id, object{"name": "stolen"})
	call(t, 404, other, "PUT", "/files/"+id+"/share", object{})
	call(t, 404, other, "DELETE", "/files/"+id, nil)
	call(t, 404, other, "POST", "/trash/"+id+"/restore", nil)
	call(t, 404, other, "DELETE", "/trash/"+id, nil)
	expectContent(t, owner, id, content)
	call(t, 401, "", "GET", "/files", nil)
}

func TestFinishingTwice(t *testing.T) {
	user, content := newUser(), uuid.NewString()
	ticket := start(t, user, "a.txt", content)
	put(ticket, content)
	id := ticket["id"].(string)
	parallel(5, func(int) {
		if status, out := send(user, "POST", "/api/v1/uploads/"+id+"/complete", nil); status != 200 || out["id"] != id {
			t.Errorf("complete: %d %v", status, out)
		}
	})
	expectContent(t, user, id, content)
	if n := len(call(t, 200, user, "GET", "/files", nil)["files"].([]any)); n != 1 {
		t.Errorf("got %d files, want 1", n)
	}
}

// Version 1 trusted the hash a client claimed, so its objects are replaced and not reused.
func TestUnverifiedContentIsReplaced(t *testing.T) {
	user, content := newUser(), uuid.NewString()
	call(t, 200, user, "GET", "/me", nil)
	old := "uploads/" + user + "/1"
	_, err := objects.PutObject(context.Background(), testBucket, old, strings.NewReader("wrong"), 5, minio.PutObjectOptions{})
	must(err)
	db.Create(&models.FileHash{Hash: hash(content), Size: 5, MinIOKey: old})
	first := uuid.New()
	db.Create(&models.UserFile{ID: first, UserID: user, FileHash: hash(content), Filename: "a.txt"})
	expectContent(t, user, first.String(), "wrong")
	upload(t, user, "b.txt", content)
	expectContent(t, user, first.String(), content)
	if _, err := objects.StatObject(context.Background(), testBucket, old, minio.StatObjectOptions{}); err == nil {
		t.Error("the replaced object is still stored")
	}
}

// Someone deletes the last copy of some content while someone else uploads the same content.
func TestDeleteWhileUploading(t *testing.T) {
	for range 30 {
		a, b, content := newUser(), newUser(), uuid.NewString()
		old := upload(t, a, "a.txt", content)
		call(t, 204, a, "DELETE", "/files/"+old, nil)
		ticket := start(t, b, "b.txt", content)
		put(ticket, content)
		id := ticket["id"].(string)
		parallel(2, func(i int) {
			if i == 0 {
				send(a, "DELETE", "/api/v1/trash/"+old, nil)
			} else {
				send(b, "POST", "/api/v1/uploads/"+id+"/complete", nil)
			}
		})
		expectContent(t, b, id, content)
	}
}

func TestLastDeleteRemovesTheObject(t *testing.T) {
	for range 20 {
		owners, ids, content := []string{newUser(), newUser(), newUser()}, make([]string, 3), uuid.NewString()
		for i, owner := range owners {
			ids[i] = upload(t, owner, "a.txt", content)
			call(t, 204, owner, "DELETE", "/files/"+ids[i], nil)
		}
		if !stored(content) {
			t.Fatal("the trash lost its content")
		}
		parallel(3, func(i int) { send(owners[i], "DELETE", "/api/v1/trash/"+ids[i], nil) })
		if stored(content) {
			t.Fatal("object left behind")
		}
	}
}

func TestQuota(t *testing.T) {
	user := newUser()
	call(t, 200, user, "GET", "/me", nil)
	db.Model(&models.User{}).Where("id = ?", user).Update("storage_quota", 100)
	begin := func(size int64) int {
		status, _ := send(user, "POST", "/api/v1/uploads", object{"name": "a", "size": size, "hash": hash(uuid.NewString())})
		return status
	}
	if got := begin(-1); got != 400 {
		t.Errorf("negative size: %d", got)
	}
	if got := begin(cfg.MaxFileSize + 1); got != 413 {
		t.Errorf("large file: %d", got)
	}

	var mu sync.Mutex
	results := map[int]int{}
	parallel(10, func(int) {
		status := begin(30)
		mu.Lock()
		results[status]++
		mu.Unlock()
	})
	if results[200] != 3 || results[507] != 7 {
		t.Errorf("parallel uploads: %v, want 3 accepted", results)
	}

	// Cancelled uploads and deleted files give their space back, trashed files do not.
	var pending []models.Upload
	db.Find(&pending, "user_id = ?", user)
	for _, p := range pending {
		call(t, 204, user, "DELETE", "/uploads/"+p.ID.String(), nil)
	}
	content := uuid.NewString() + uuid.NewString()
	id := upload(t, user, "a.txt", content)
	upload(t, user, "copy.txt", content)
	account := call(t, 200, user, "GET", "/me", nil)
	if account["storage_used"] != 72.0 || account["storage_saved"] != 72.0 || account["usage"].(object)["text/plain"] != 72.0 {
		t.Errorf("account: %v", account)
	}
	call(t, 204, user, "DELETE", "/files/"+id, nil)
	if got := begin(30); got != 507 {
		t.Errorf("over quota: %d", got)
	}
}

func share(t *testing.T, user, id string, settings object) string {
	t.Helper()
	return call(t, 200, user, "PUT", "/files/"+id+"/share", settings)["id"].(string)
}

func TestShare(t *testing.T) {
	a, b, content := newUser(), newUser(), uuid.NewString()
	fileA, fileB := upload(t, a, "a.txt", content), upload(t, b, "b.txt", content)
	linkA, linkB := share(t, a, fileA, object{}), share(t, b, fileB, object{})

	info := call(t, 200, "", "GET", "/shares/"+linkA, nil)
	if info["name"] != "a.txt" || info["size"] != 36.0 || len(info) != 4 {
		t.Errorf("share info: %v", info)
	}
	address := call(t, 200, "", "POST", "/shares/"+linkA+"/download", object{})["url"].(string)
	if _, got, _ := fetch(address); got != content {
		t.Errorf("downloaded %q", got)
	}
	if strings.Contains(address, a) {
		t.Error("the address reveals the owner")
	}
	bare, _ := url.Parse(address)
	if status, _, _ := fetch(bare.Scheme + "://" + bare.Host + bare.Path); status != 403 {
		t.Errorf("unsigned address: %d", status)
	}

	// Another user's link to the same content is not affected.
	call(t, 204, b, "DELETE", "/files/"+fileB+"/share", nil)
	call(t, 404, "", "GET", "/shares/"+linkB, nil)
	call(t, 200, "", "GET", "/shares/"+linkA, nil)

	if again := share(t, a, fileA, object{}); again != linkA {
		t.Error("changing settings changed the link")
	}
	call(t, 204, a, "DELETE", "/files/"+fileA, nil)
	call(t, 404, "", "POST", "/shares/"+linkA+"/download", object{})
	call(t, 204, a, "POST", "/trash/"+fileA+"/restore", nil)
	call(t, 200, "", "GET", "/shares/"+linkA, nil)
}

func TestShareLimits(t *testing.T) {
	user := newUser()
	id := upload(t, user, "a.txt", uuid.NewString())
	link := share(t, user, id, object{"password": "hunter2"})
	download := "/shares/" + link + "/download"
	call(t, 403, "", "POST", download, object{})
	call(t, 403, "", "POST", download, object{"password": "wrong"})
	call(t, 200, "", "POST", download, object{"password": "hunter2"})
	share(t, user, id, object{"max_downloads": 5}) // keeps the password
	call(t, 403, "", "POST", download, object{})
	share(t, user, id, object{"password": "", "max_downloads": 5})

	var mu sync.Mutex
	served := 0
	parallel(12, func(i int) {
		status, _ := send("", "POST", "/api/v1"+download, object{}, "X-Real-IP", fmt.Sprint("10.0.0.", i))
		if status == 200 {
			mu.Lock()
			served++
			mu.Unlock()
		}
	})
	if served != 4 {
		t.Errorf("%d more downloads after the first, want 4", served)
	}
	call(t, 410, "", "GET", "/shares/"+link, nil)

	call(t, 400, user, "PUT", "/files/"+id+"/share", object{"expires_at": time.Now().Add(-time.Hour)})
	call(t, 400, user, "PUT", "/files/"+id+"/share", object{"max_downloads": 0})
	share(t, user, id, object{"expires_at": time.Now().Add(time.Hour)})
	call(t, 200, "", "GET", "/shares/"+link, nil)
	db.Model(&models.ShareLink{}).Where("id = ?", link).Update("expires_at", time.Now().Add(-time.Second))
	call(t, 410, "", "GET", "/shares/"+link, nil)
}

func TestFirstRequestsOfANewUser(t *testing.T) {
	users := make([]string, 10)
	for i := range users {
		users[i] = newUser()
	}
	parallel(100, func(i int) {
		user := users[i/10]
		if status, out := send(user, "GET", "/api/v1/me", nil); status != 200 {
			t.Errorf("%d %v", status, out)
		}
	})
}

func TestListing(t *testing.T) {
	user := newUser()
	const total = 120
	blob := models.FileHash{Hash: hash(user), Size: 5, MinIOKey: "blobs/" + hash(user)}
	small := models.FileHash{Hash: hash(user + "small"), Size: 1, MinIOKey: "blobs/x"}
	call(t, 200, user, "GET", "/me", nil)
	db.Create(&[]models.FileHash{blob, small})
	now := time.Now()
	for i := range total {
		content := blob.Hash
		if i%2 == 0 {
			content = small.Hash
		}
		folder := ""
		if i < 3 {
			folder = "Work"
		}
		// Every ten files share a time, so the order also depends on the id.
		db.Create(&models.UserFile{ID: uuid.New(), UserID: user, FileHash: content, Folder: folder,
			Filename: fmt.Sprintf("File_%03d%%.txt", i), UploadedAt: now.Add(time.Duration(i/10) * time.Second)})
	}
	for _, by := range []string{"date", "name", "size"} {
		for _, order := range []string{"asc", "desc"} {
			seen, cursor, values := map[string]bool{}, "", []string{}
			for {
				page := call(t, 200, user, "GET", "/files?sort="+by+"&order="+order+"&cursor="+cursor, nil)
				for _, f := range page["files"].([]any) {
					file := f.(object)
					seen[file["id"].(string)] = true
					values = append(values, fmt.Sprint(map[string]any{"date": file["uploaded_at"], "name": file["name"], "size": file["size"]}[by]))
				}
				if cursor = page["next_cursor"].(string); cursor == "" {
					break
				}
			}
			if len(seen) != total || len(values) != total {
				t.Errorf("%s %s: %d files, %d rows, want %d", by, order, len(seen), len(values), total)
			}
			if by != "date" && !sort.SliceIsSorted(values, func(i, j int) bool { return (values[i] < values[j]) == (order == "asc") && values[i] != values[j] }) {
				t.Errorf("%s %s is not sorted", by, order)
			}
		}
	}
	for query, want := range map[string]int{
		"search=file_01": 10, "search=9%25.": 12, "search=%25%25": 0, "folder=Work": 3, "view=trash": 0, "view=shared": 0,
	} {
		if got := len(call(t, 200, user, "GET", "/files?"+query, nil)["files"].([]any)); got != want {
			t.Errorf("%s: %d files, want %d", query, got, want)
		}
	}
	for _, query := range []string{"sort=x", "view=x", "cursor=x", "search=%00", "search=%ff"} {
		call(t, 400, user, "GET", "/files?"+query, nil)
	}
}

func TestRenameAndMove(t *testing.T) {
	user := newUser()
	id := upload(t, user, "a.txt", uuid.NewString())
	file := call(t, 200, user, "PATCH", "/files/"+id, object{"name": " b.txt ", "folder": "Work"})
	if file["name"] != "b.txt" || file["folder"] != "Work" {
		t.Errorf("%v", file)
	}
	if file := call(t, 200, user, "PATCH", "/files/"+id, object{"folder": ""}); file["name"] != "b.txt" || file["folder"] != "" {
		t.Errorf("%v", file)
	}
	for _, name := range []string{"", "  ", "a\nb", strings.Repeat("é", 256)} {
		call(t, 400, user, "PATCH", "/files/"+id, object{"name": name})
	}
	call(t, 200, user, "PATCH", "/files/"+id, object{"name": strings.Repeat("é", 255)})
}

func TestOnlySafeTypesOpenInTheBrowser(t *testing.T) {
	user := newUser()
	for mimeType, want := range map[string]string{"text/plain": "inline", "text/html": "attachment", "image/svg+xml": "attachment"} {
		id := upload(t, user, "a", uuid.NewString())
		db.Model(&models.UserFile{}).Where("id = ?", id).Update("mime_type", mimeType)
		_, _, header := fetch(call(t, 200, user, "GET", "/files/"+id+"/download?inline=true", nil)["url"].(string))
		if !strings.HasPrefix(header.Get("Content-Disposition"), want) {
			t.Errorf("%s: %s", mimeType, header.Get("Content-Disposition"))
		}
	}
}

func TestSweep(t *testing.T) {
	user, content := newUser(), uuid.NewString()
	id := upload(t, user, "old.txt", content)
	kept := upload(t, user, "new.txt", uuid.NewString())
	call(t, 204, user, "DELETE", "/files/"+id, nil)
	call(t, 204, user, "DELETE", "/files/"+kept, nil)
	expired := start(t, user, "abandoned.txt", uuid.NewString())["id"].(string)
	db.Unscoped().Model(&models.UserFile{}).Where("id = ?", id).Update("deleted_at", time.Now().AddDate(0, 0, -31))
	db.Model(&models.Upload{}).Where("id = ?", expired).Update("expires_at", time.Now().Add(-time.Minute))
	if err := files.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	if stored(content) {
		t.Error("old trash still stored")
	}
	call(t, 204, user, "POST", "/trash/"+kept+"/restore", nil)
	call(t, 404, user, "DELETE", "/uploads/"+expired, nil)
}

func TestAdmin(t *testing.T) {
	admin, user, content := newUser(), newUser(), uuid.NewString()
	upload(t, user, "a.txt", content)
	call(t, 403, admin, "GET", "/admin/users", nil)
	db.Model(&models.User{}).Where("id = ?", admin).Update("role", models.RoleAdmin)
	if total := call(t, 200, admin, "GET", "/admin/users", nil)["total"].(float64); total < 2 {
		t.Errorf("%v users", total)
	}
	if stats := call(t, 200, admin, "GET", "/admin/stats", nil); stats["files"].(float64) < 1 || stats["stored_bytes"].(float64) < 36 {
		t.Errorf("stats: %v", stats)
	}
	call(t, 204, admin, "PATCH", "/admin/users/"+user, object{"storage_quota": 1000})
	call(t, 400, admin, "PATCH", "/admin/users/"+user, object{"storage_quota": cfg.MaxQuota + 1})
	call(t, 400, admin, "PATCH", "/admin/users/"+user, object{"role": "owner"})
	call(t, 404, admin, "PATCH", "/admin/users/nobody", object{"role": "admin"})
	call(t, 204, admin, "DELETE", "/admin/users/"+user, nil)
	if stored(content) {
		t.Error("a deleted user's file is still stored")
	}
	call(t, 200, user, "GET", "/me", nil) // starts again with an empty account
}

func TestRateLimit(t *testing.T) {
	slow := *cfg
	slow.RatePerSecond, slow.RateBurst = 0.01, 5
	limited, err := NewRouter(&slow, db, nil, files, nil, nil)
	must(err)
	allowed := func(header string) (n int) {
		for i := range 20 {
			r := httptest.NewRequest("GET", "/api/v1/shares/none", nil)
			r.Header.Set(header, fmt.Sprint("10.1.1.", i))
			w := httptest.NewRecorder()
			limited.ServeHTTP(w, r)
			if w.Code != http.StatusTooManyRequests {
				n++
			}
		}
		return n
	}
	if n := allowed("X-Forwarded-For"); n != 5 {
		t.Errorf("a forged address got %d requests through, want 5", n)
	}
	if n := allowed("X-Real-IP"); n != 20 {
		t.Errorf("20 clients behind the proxy got %d requests through, want 20", n)
	}
}

func TestHealthAndOldLinks(t *testing.T) {
	if status, out := send("", "GET", "/health", nil); status != 200 {
		t.Errorf("health: %d %v", status, out)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/share/abc12345", nil))
	if w.Code != 302 || w.Header().Get("Location") != cfg.AppURL+"/s/abc12345" {
		t.Errorf("old link: %d %s", w.Code, w.Header().Get("Location"))
	}
}

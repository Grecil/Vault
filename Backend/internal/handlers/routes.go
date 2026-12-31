package handlers

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"filevault-backend/internal/apperr"
	"filevault-backend/internal/config"
	"filevault-backend/internal/middleware"
	"filevault-backend/internal/services"
	"filevault-backend/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type API struct {
	cfg     *config.Config
	db      *gorm.DB
	storage *storage.MinIO
	files   *services.FileService
	users   *services.UserService
}

// NewRouter builds the HTTP API. identify returns the id of the user who sent a request.
func NewRouter(cfg *config.Config, db *gorm.DB, store *storage.MinIO, files *services.FileService,
	users *services.UserService, identify func(*http.Request) string) (*gin.Engine, error) {
	a := &API{cfg, db, store, files, users}

	r := gin.New()
	if err := r.SetTrustedProxies(nil); err != nil {
		return nil, err
	}
	r.TrustedPlatform = cfg.ClientIPHeader
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS, middleware.LimitBody)

	r.GET("/health", a.health)
	r.GET("/share/:id", a.redirectShare)

	v1 := r.Group("/api/v1")

	public := v1.Group("/shares/:id", middleware.RateLimit(cfg.RatePerSecond, cfg.RateBurst))
	public.GET("", a.getShare)
	// Slower than the rest, so that passwords cannot be guessed.
	public.POST("/download", middleware.RateLimit(0.2, 10), a.downloadShare)

	private := v1.Group("", middleware.RequireUser(identify, users), middleware.RateLimit(cfg.RatePerSecond, cfg.RateBurst))
	private.GET("/me", a.account)

	private.POST("/uploads", a.startUpload)
	private.POST("/uploads/:id/complete", a.finishUpload)
	private.DELETE("/uploads/:id", a.cancelUpload)

	private.GET("/files", a.listFiles)
	private.PATCH("/files/:id", a.updateFile)
	private.DELETE("/files/:id", a.trashFile)
	private.GET("/files/:id/download", a.downloadFile)
	private.PUT("/files/:id/share", a.shareFile)
	private.DELETE("/files/:id/share", a.unshareFile)

	private.DELETE("/trash", a.emptyTrash)
	private.POST("/trash/:id/restore", a.restoreFile)
	private.DELETE("/trash/:id", a.deleteFile)

	admin := private.Group("/admin", middleware.RequireAdmin)
	admin.GET("/stats", a.stats)
	admin.GET("/users", a.listUsers)
	admin.PATCH("/users/:id", a.updateUser)
	admin.DELETE("/users/:id", a.deleteUser)
	return r, nil
}

func (a *API) health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	status, checks := http.StatusOK, gin.H{"database": "ok", "storage": "ok"}
	if err := a.db.WithContext(ctx).Exec("SELECT 1").Error; err != nil {
		status, checks["database"] = http.StatusServiceUnavailable, "unreachable"
	}
	if err := a.storage.Ping(ctx); err != nil {
		status, checks["storage"] = http.StatusServiceUnavailable, "unreachable"
	}
	c.JSON(status, checks)
}

// redirectShare keeps the links of version 1 working, which pointed at the API.
func (a *API) redirectShare(c *gin.Context) {
	c.Redirect(http.StatusFound, a.cfg.AppURL+"/s/"+url.PathEscape(c.Param("id")))
}

// reply sends the result of a service call, or 204 when there is nothing to send.
func reply(c *gin.Context, body any, err error) {
	switch {
	case err != nil:
		apperr.Abort(c, err)
	case body == nil:
		c.Status(http.StatusNoContent)
	default:
		c.JSON(http.StatusOK, body)
	}
}

func bind(c *gin.Context, into any) bool {
	if err := c.ShouldBindJSON(into); err != nil {
		apperr.Abort(c, apperr.Invalid("Invalid request body"))
		return false
	}
	return true
}

func pathID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperr.Abort(c, apperr.NotFound)
	}
	return id, err == nil
}

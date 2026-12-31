package handlers

import (
	"context"

	"filevault-backend/internal/middleware"
	"filevault-backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (a *API) startUpload(c *gin.Context) {
	var in services.NewUpload
	if bind(c, &in) {
		ticket, err := a.files.StartUpload(c.Request.Context(), middleware.User(c), in)
		reply(c, ticket, err)
	}
}

func (a *API) finishUpload(c *gin.Context) {
	if id, ok := pathID(c); ok {
		file, err := a.files.FinishUpload(c.Request.Context(), middleware.User(c).ID, id)
		reply(c, file, err)
	}
}

func (a *API) listFiles(c *gin.Context) {
	page, err := a.files.List(c.Request.Context(), middleware.User(c).ID, services.ListQuery{
		View:   c.Query("view"),
		Search: c.Query("search"),
		Folder: c.Query("folder"),
		Sort:   c.DefaultQuery("sort", "date"),
		Asc:    c.Query("order") == "asc",
		Cursor: c.Query("cursor"),
	})
	reply(c, page, err)
}

func (a *API) updateFile(c *gin.Context) {
	var in struct {
		Name   *string `json:"name"`
		Folder *string `json:"folder"`
	}
	if id, ok := pathID(c); ok && bind(c, &in) {
		file, err := a.files.Update(c.Request.Context(), middleware.User(c).ID, id, in.Name, in.Folder)
		reply(c, file, err)
	}
}

func (a *API) downloadFile(c *gin.Context) {
	if id, ok := pathID(c); ok {
		url, err := a.files.DownloadURL(c.Request.Context(), middleware.User(c).ID, id, c.Query("inline") == "true")
		reply(c, gin.H{"url": url}, err)
	}
}

func (a *API) shareFile(c *gin.Context) {
	var in services.ShareSettings
	if id, ok := pathID(c); ok && bind(c, &in) {
		share, err := a.files.Share(c.Request.Context(), middleware.User(c).ID, id, in)
		reply(c, share, err)
	}
}

func (a *API) cancelUpload(c *gin.Context) { a.onFile(c, a.files.CancelUpload) }
func (a *API) trashFile(c *gin.Context)    { a.onFile(c, a.files.Trash) }
func (a *API) restoreFile(c *gin.Context)  { a.onFile(c, a.files.Restore) }
func (a *API) deleteFile(c *gin.Context)   { a.onFile(c, a.files.Delete) }
func (a *API) unshareFile(c *gin.Context)  { a.onFile(c, a.files.Unshare) }

func (a *API) onFile(c *gin.Context, do func(context.Context, string, uuid.UUID) error) {
	if id, ok := pathID(c); ok {
		reply(c, nil, do(c.Request.Context(), middleware.User(c).ID, id))
	}
}

func (a *API) emptyTrash(c *gin.Context) {
	reply(c, nil, a.files.EmptyTrash(c.Request.Context(), middleware.User(c).ID))
}

func (a *API) getShare(c *gin.Context) {
	share, err := a.files.PublicShare(c.Request.Context(), c.Param("id"))
	reply(c, share, err)
}

func (a *API) downloadShare(c *gin.Context) {
	var in struct {
		Password string `json:"password"`
	}
	if bind(c, &in) {
		url, err := a.files.DownloadShare(c.Request.Context(), c.Param("id"), in.Password)
		reply(c, gin.H{"url": url}, err)
	}
}

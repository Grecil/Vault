// Package apperr defines the errors that are safe to show to API clients.
package apperr

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"error"`
}

func (e *Error) Error() string { return e.Message }

func Invalid(message string) *Error {
	return &Error{http.StatusBadRequest, "INVALID_REQUEST", message}
}

var (
	Unauthorized  = &Error{http.StatusUnauthorized, "UNAUTHORIZED", "Sign in to continue"}
	Forbidden     = &Error{http.StatusForbidden, "FORBIDDEN", "Admin access required"}
	WrongPassword = &Error{http.StatusForbidden, "WRONG_PASSWORD", "Wrong password"}
	NotFound      = &Error{http.StatusNotFound, "NOT_FOUND", "Not found"}
	NotUploaded   = &Error{http.StatusConflict, "NOT_UPLOADED", "The file has not been uploaded yet"}
	ShareEnded    = &Error{http.StatusGone, "SHARE_ENDED", "This link has expired"}
	FileTooLarge  = &Error{http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "File is too large"}
	QuotaExceeded = &Error{http.StatusInsufficientStorage, "QUOTA_EXCEEDED", "Not enough storage left"}
	RateLimited   = &Error{http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests"}
	Internal      = &Error{http.StatusInternalServerError, "INTERNAL", "Unable to complete the request. Try again."}
)

// Abort ends the request with an error. Anything that is not an Error is logged, and the client
// only learns that something went wrong.
func Abort(c *gin.Context, err error) {
	var known *Error
	var pg *pgconn.PgError
	switch {
	case errors.As(err, &known):
	case errors.Is(err, gorm.ErrRecordNotFound):
		known = NotFound
	case errors.As(err, &pg) && strings.HasPrefix(pg.Code, "22"): // a value Postgres cannot represent
		known = Invalid("Invalid value")
	default:
		known = Internal
		if c.Request.Context().Err() == nil {
			slog.Error("request failed", "method", c.Request.Method, "route", c.FullPath(), "error", err)
		}
	}
	c.AbortWithStatusJSON(known.Status, known)
}

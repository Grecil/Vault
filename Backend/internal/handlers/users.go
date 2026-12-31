package handlers

import (
	"strconv"

	"filevault-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func (a *API) account(c *gin.Context) {
	account, err := a.users.Account(c.Request.Context(), middleware.User(c))
	reply(c, account, err)
}

func (a *API) stats(c *gin.Context) {
	stats, err := a.users.Stats(c.Request.Context())
	reply(c, stats, err)
}

func (a *API) listUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	users, total, err := a.users.List(c.Request.Context(), max(page, 1))
	reply(c, gin.H{"users": users, "total": total}, err)
}

func (a *API) updateUser(c *gin.Context) {
	var in struct {
		Role  *string `json:"role"`
		Quota *int64  `json:"storage_quota"`
	}
	if bind(c, &in) {
		reply(c, nil, a.users.Update(c.Request.Context(), c.Param("id"), in.Role, in.Quota))
	}
}

func (a *API) deleteUser(c *gin.Context) {
	reply(c, nil, a.users.Delete(c.Request.Context(), c.Param("id")))
}

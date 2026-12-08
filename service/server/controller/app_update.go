package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/server/service"
)

func AppUpdate(ctx *gin.Context) {
	if !service.OpenWrtUpdates() {
		ctx.AbortWithStatus(http.StatusNotFound)
		return
	}
	// Registration closes after the first account. Fail closed for legacy multi-user databases.
	accounts, err := configure.GetAccounts()
	if err != nil || len(accounts) != 1 || accounts[0][0] != ctx.GetString("Name") {
		ctx.AbortWithStatus(http.StatusForbidden)
		return
	}
	switch ctx.Request.Method {
	case http.MethodPut:
		var body struct {
			Enabled *bool `json:"enabled"`
		}
		if ctx.ShouldBindJSON(&body) != nil || body.Enabled == nil {
			ctx.AbortWithStatus(http.StatusBadRequest)
			return
		}
		if err := service.SetAppUpdate(*body.Enabled); err != nil {
			common.ResponseError(ctx, err)
			return
		}
	case http.MethodPost:
		go service.CheckAppUpdate(ctx.Query("install") == "true")
	}
	common.ResponseSuccess(ctx, service.AppUpdateStatus())
}

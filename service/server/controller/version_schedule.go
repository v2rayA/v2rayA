package controller

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/server/service"
)

func VersionSchedule(ctx *gin.Context) {
	if ctx.Request.Method == http.MethodGet {
		s, err := configure.GetVersionSchedule()
		if err != nil {
			common.ResponseError(ctx, logError(err))
			return
		}
		common.ResponseSuccess(ctx, s)
		return
	}
	var s configure.VersionSchedule
	if err := ctx.ShouldBindJSON(&s); err != nil {
		common.ResponseError(ctx, badRequest("versionSchedule", err))
		return
	}
	next, err := service.NextVersionCheck(s, service.VersionCheckTime())
	if err != nil {
		common.ResponseError(ctx, badRequest("versionSchedule", err))
		return
	}
	if ctx.Request.Method == http.MethodPut {
		release, ok := beginMutation(ctx)
		if !ok {
			return
		}
		defer release()
		if err := service.SaveVersionSchedule(s); err != nil {
			common.ResponseError(ctx, logError(err))
			return
		}
	}
	// Return the service's wall clock, even when the browser is in another zone.
	name, offset := next.Zone()
	zone := fmt.Sprintf("%s (UTC%+d)", name, offset/3600)
	if offset%3600 != 0 {
		zone = next.Format("MST (UTC-07:00)")
	}
	common.ResponseSuccess(ctx, gin.H{"next": next.Format("2006-01-02T15:04"), "zone": zone})
}

package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/server/service"
)

func GetTproxyWhiteIpGroups(ctx *gin.Context) {
	resp := configure.GetTproxyWhiteIpGroups()
	common.ResponseSuccess(ctx, gin.H{
		"countryCodes": resp.CountryCodes,
		"customIps":    resp.CustomIps,
	})
}

func PutTproxyWhiteIpGroups(ctx *gin.Context) {
	release, ok := beginMutation(ctx)
	if !ok {
		return
	}
	defer release()
	var data configure.TproxyWhiteIpGroups
	err := ctx.ShouldBindJSON(&data)
	if err != nil {
		common.ResponseError(ctx, badRequest("countryCodes and customIps", "request body must be {\"countryCodes\": [string], \"customIps\": [string]}"))
		return
	}
	if err := service.UpdateTproxyWhiteIpGroups(data); err != nil {
		common.ResponseError(ctx, logError(err))
		return
	}
	common.ResponseSuccess(ctx, nil)
}

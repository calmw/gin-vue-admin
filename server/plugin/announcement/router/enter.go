package router

import "github.com/flipped-aurora/gin-vue-admin/server/plugin/announcement/api"

var (
	Router  = new(router)
	apiInfo = api.Api.Info
	apiAnn  = api.Api.Ann
)

type router struct {
	Info info
	Ann  ann
}

package api

import "github.com/flipped-aurora/gin-vue-admin/server/plugin/announcement/service"

var (
	Api         = new(api)
	serviceInfo = service.Service.Info
	serviceAnn  = service.Service.Ann
)

type api struct {
	Info info
	Ann  ann
}

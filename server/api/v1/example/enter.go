package example

import "github.com/flipped-aurora/gin-vue-admin/server/service"

type ApiGroup struct {
	CustomerApi
	FileUploadAndDownloadApi
	AttachmentCategoryApi
	AmmSellRecordApi
	AmmEoaMonitorAddressApi
	AmmConfigApi
}

var (
	customerService              = service.ServiceGroupApp.ExampleServiceGroup.CustomerService
	fileUploadAndDownloadService = service.ServiceGroupApp.ExampleServiceGroup.FileUploadAndDownloadService
	attachmentCategoryService    = service.ServiceGroupApp.ExampleServiceGroup.AttachmentCategoryService
	ammSellRecordService         = service.ServiceGroupApp.ExampleServiceGroup.AmmSellRecordService
	ammEoaMonitorAddressService  = service.ServiceGroupApp.ExampleServiceGroup.AmmEoaMonitorAddressService
	ammConfigService             = service.ServiceGroupApp.ExampleServiceGroup.AmmConfigService
)

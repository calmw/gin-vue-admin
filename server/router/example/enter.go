package example

import (
	api "github.com/flipped-aurora/gin-vue-admin/server/api/v1"
)

type RouterGroup struct {
	CustomerRouter
	FileUploadAndDownloadRouter
	AttachmentCategoryRouter
	AmmSellRecordRouter
	AmmEoaMonitorAddressRouter
	AmmConfigRouter
}

var (
	exaCustomerApi              = api.ApiGroupApp.ExampleApiGroup.CustomerApi
	exaFileUploadAndDownloadApi = api.ApiGroupApp.ExampleApiGroup.FileUploadAndDownloadApi
	attachmentCategoryApi       = api.ApiGroupApp.ExampleApiGroup.AttachmentCategoryApi
	ammSellRecordApi            = api.ApiGroupApp.ExampleApiGroup.AmmSellRecordApi
	ammEoaMonitorAddressApi     = api.ApiGroupApp.ExampleApiGroup.AmmEoaMonitorAddressApi
	ammConfigApi                = api.ApiGroupApp.ExampleApiGroup.AmmConfigApi
)

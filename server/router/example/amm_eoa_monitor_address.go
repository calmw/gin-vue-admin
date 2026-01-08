package example

import (
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type AmmEoaMonitorAddressRouter struct{}

// InitAmmEoaMonitorAddressRouter 初始化 EOA监控地址表表 路由信息
func (s *AmmEoaMonitorAddressRouter) InitAmmEoaMonitorAddressRouter(Router *gin.RouterGroup, PublicRouter *gin.RouterGroup) {
	ammEoaMonitorAddressRouter := Router.Group("ammEoaMonitorAddress").Use(middleware.OperationRecord())
	ammEoaMonitorAddressRouterWithoutRecord := Router.Group("ammEoaMonitorAddress")
	ammEoaMonitorAddressRouterWithoutAuth := PublicRouter.Group("ammEoaMonitorAddress")
	{
		ammEoaMonitorAddressRouter.POST("createAmmEoaMonitorAddress", ammEoaMonitorAddressApi.CreateAmmEoaMonitorAddress)             // 新建EOA监控地址表表
		ammEoaMonitorAddressRouter.DELETE("deleteAmmEoaMonitorAddress", ammEoaMonitorAddressApi.DeleteAmmEoaMonitorAddress)           // 删除EOA监控地址表表
		ammEoaMonitorAddressRouter.DELETE("deleteAmmEoaMonitorAddressByIds", ammEoaMonitorAddressApi.DeleteAmmEoaMonitorAddressByIds) // 批量删除EOA监控地址表表
		ammEoaMonitorAddressRouter.PUT("updateAmmEoaMonitorAddress", ammEoaMonitorAddressApi.UpdateAmmEoaMonitorAddress)              // 更新EOA监控地址表表
	}
	{
		ammEoaMonitorAddressRouterWithoutRecord.GET("findAmmEoaMonitorAddress", ammEoaMonitorAddressApi.FindAmmEoaMonitorAddress)       // 根据ID获取EOA监控地址表表
		ammEoaMonitorAddressRouterWithoutRecord.GET("getAmmEoaMonitorAddressList", ammEoaMonitorAddressApi.GetAmmEoaMonitorAddressList) // 获取EOA监控地址表表列表
	}
	{
		ammEoaMonitorAddressRouterWithoutAuth.GET("getAmmEoaMonitorAddressPublic", ammEoaMonitorAddressApi.GetAmmEoaMonitorAddressPublic) // EOA监控地址表表开放接口
	}
}

package example

import (
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type AmmSellRecordRouter struct{}

// InitAmmSellRecordRouter 初始化 卖出记录 路由信息
func (s *AmmSellRecordRouter) InitAmmSellRecordRouter(Router *gin.RouterGroup, PublicRouter *gin.RouterGroup) {
	ammSellRecordRouter := Router.Group("ammSellRecord").Use(middleware.OperationRecord())
	ammSellRecordRouterWithoutRecord := Router.Group("ammSellRecord")
	ammSellRecordRouterWithoutAuth := PublicRouter.Group("ammSellRecord")
	{
		ammSellRecordRouter.POST("createAmmSellRecord", ammSellRecordApi.CreateAmmSellRecord)             // 新建卖出记录
		ammSellRecordRouter.DELETE("deleteAmmSellRecord", ammSellRecordApi.DeleteAmmSellRecord)           // 删除卖出记录
		ammSellRecordRouter.DELETE("deleteAmmSellRecordByIds", ammSellRecordApi.DeleteAmmSellRecordByIds) // 批量删除卖出记录
		ammSellRecordRouter.PUT("updateAmmSellRecord", ammSellRecordApi.UpdateAmmSellRecord)              // 更新卖出记录
	}
	{
		ammSellRecordRouterWithoutRecord.GET("findAmmSellRecord", ammSellRecordApi.FindAmmSellRecord)       // 根据ID获取卖出记录
		ammSellRecordRouterWithoutRecord.GET("getAmmSellRecordList", ammSellRecordApi.GetAmmSellRecordList) // 获取卖出记录列表
	}
	{
		ammSellRecordRouterWithoutAuth.GET("getAmmSellRecordPublic", ammSellRecordApi.GetAmmSellRecordPublic) // 卖出记录开放接口
	}
}

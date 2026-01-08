package example

import (
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type AmmConfigRouter struct{}

// InitAmmConfigRouter 初始化 AMM配置 路由信息
func (s *AmmConfigRouter) InitAmmConfigRouter(Router *gin.RouterGroup, PublicRouter *gin.RouterGroup) {
	ammConfigRouter := Router.Group("ammConfig").Use(middleware.OperationRecord())
	ammConfigRouterWithoutRecord := Router.Group("ammConfig")
	ammConfigRouterWithoutAuth := PublicRouter.Group("ammConfig")
	{
		ammConfigRouter.POST("createAmmConfig", ammConfigApi.CreateAmmConfig)             // 新建AMM配置
		ammConfigRouter.DELETE("deleteAmmConfig", ammConfigApi.DeleteAmmConfig)           // 删除AMM配置
		ammConfigRouter.DELETE("deleteAmmConfigByIds", ammConfigApi.DeleteAmmConfigByIds) // 批量删除AMM配置
		ammConfigRouter.PUT("updateAmmConfig", ammConfigApi.UpdateAmmConfig)              // 更新AMM配置
	}
	{
		ammConfigRouterWithoutRecord.GET("findAmmConfig", ammConfigApi.FindAmmConfig)       // 根据ID获取AMM配置
		ammConfigRouterWithoutRecord.GET("getAmmConfigList", ammConfigApi.GetAmmConfigList) // 获取AMM配置列表
	}
	{
		ammConfigRouterWithoutAuth.GET("getAmmConfigPublic", ammConfigApi.GetAmmConfigPublic) // AMM配置开放接口
	}
}

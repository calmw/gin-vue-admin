package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type SystemARouter struct{}

// InitSystemARouter 初始化 AA 路由信息
func (s *SystemARouter) InitSystemARouter(Router *gin.RouterGroup, PublicRouter *gin.RouterGroup) {
	systemARouter := Router.Group("systemA").Use(middleware.OperationRecord())
	systemARouterWithoutRecord := Router.Group("systemA")
	systemARouterWithoutAuth := PublicRouter.Group("systemA")
	{
		systemARouter.POST("createSystemA", systemAApi.CreateSystemA)             // 新建AA
		systemARouter.DELETE("deleteSystemA", systemAApi.DeleteSystemA)           // 删除AA
		systemARouter.DELETE("deleteSystemAByIds", systemAApi.DeleteSystemAByIds) // 批量删除AA
		systemARouter.PUT("updateSystemA", systemAApi.UpdateSystemA)              // 更新AA
	}
	{
		systemARouterWithoutRecord.GET("findSystemA", systemAApi.FindSystemA)       // 根据ID获取AA
		systemARouterWithoutRecord.GET("getSystemAList", systemAApi.GetSystemAList) // 获取AA列表
	}
	{
		systemARouterWithoutAuth.GET("getSystemAPublic", systemAApi.GetSystemAPublic) // AA开放接口
	}
}

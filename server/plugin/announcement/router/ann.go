package router

import (
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

var Ann = new(ann)

type ann struct{}

// Init 初始化 Ann 路由信息
func (r *ann) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	{
		group := private.Group("ann").Use(middleware.OperationRecord())
		group.POST("createAnn", apiAnn.CreateAnn)             // 新建Ann
		group.DELETE("deleteAnn", apiAnn.DeleteAnn)           // 删除Ann
		group.DELETE("deleteAnnByIds", apiAnn.DeleteAnnByIds) // 批量删除Ann
		group.PUT("updateAnn", apiAnn.UpdateAnn)              // 更新Ann
	}
	{
		group := private.Group("ann")
		group.GET("findAnn", apiAnn.FindAnn)       // 根据ID获取Ann
		group.GET("getAnnList", apiAnn.GetAnnList) // 获取Ann列表
	}
	{
		group := public.Group("ann")
		group.GET("getAnnPublic", apiAnn.GetAnnPublic) // Ann开放接口
	}
}

package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	systemReq "github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type SystemAApi struct{}

// CreateSystemA 创建AA
// @Tags SystemA
// @Summary 创建AA
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body system.SystemA true "创建AA"
// @Success 200 {object} response.Response{msg=string} "创建成功"
// @Router /systemA/createSystemA [post]
func (systemAApi *SystemAApi) CreateSystemA(c *gin.Context) {
	// 创建业务用Context
	ctx := c.Request.Context()

	var systemA system.SystemA
	err := c.ShouldBindJSON(&systemA)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = systemAService.CreateSystemA(ctx, &systemA)
	if err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("创建失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("创建成功", c)
}

// DeleteSystemA 删除AA
// @Tags SystemA
// @Summary 删除AA
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body system.SystemA true "删除AA"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /systemA/deleteSystemA [delete]
func (systemAApi *SystemAApi) DeleteSystemA(c *gin.Context) {
	// 创建业务用Context
	ctx := c.Request.Context()

	ID := c.Query("ID")
	err := systemAService.DeleteSystemA(ctx, ID)
	if err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// DeleteSystemAByIds 批量删除AA
// @Tags SystemA
// @Summary 批量删除AA
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Success 200 {object} response.Response{msg=string} "批量删除成功"
// @Router /systemA/deleteSystemAByIds [delete]
func (systemAApi *SystemAApi) DeleteSystemAByIds(c *gin.Context) {
	// 创建业务用Context
	ctx := c.Request.Context()

	IDs := c.QueryArray("IDs[]")
	err := systemAService.DeleteSystemAByIds(ctx, IDs)
	if err != nil {
		global.GVA_LOG.Error("批量删除失败!", zap.Error(err))
		response.FailWithMessage("批量删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("批量删除成功", c)
}

// UpdateSystemA 更新AA
// @Tags SystemA
// @Summary 更新AA
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body system.SystemA true "更新AA"
// @Success 200 {object} response.Response{msg=string} "更新成功"
// @Router /systemA/updateSystemA [put]
func (systemAApi *SystemAApi) UpdateSystemA(c *gin.Context) {
	// 从ctx获取标准context进行业务行为
	ctx := c.Request.Context()

	var systemA system.SystemA
	err := c.ShouldBindJSON(&systemA)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = systemAService.UpdateSystemA(ctx, systemA)
	if err != nil {
		global.GVA_LOG.Error("更新失败!", zap.Error(err))
		response.FailWithMessage("更新失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// FindSystemA 用id查询AA
// @Tags SystemA
// @Summary 用id查询AA
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param ID query uint true "用id查询AA"
// @Success 200 {object} response.Response{data=system.SystemA,msg=string} "查询成功"
// @Router /systemA/findSystemA [get]
func (systemAApi *SystemAApi) FindSystemA(c *gin.Context) {
	// 创建业务用Context
	ctx := c.Request.Context()

	ID := c.Query("ID")
	resystemA, err := systemAService.GetSystemA(ctx, ID)
	if err != nil {
		global.GVA_LOG.Error("查询失败!", zap.Error(err))
		response.FailWithMessage("查询失败:"+err.Error(), c)
		return
	}
	response.OkWithData(resystemA, c)
}

// GetSystemAList 分页获取AA列表
// @Tags SystemA
// @Summary 分页获取AA列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query systemReq.SystemASearch true "分页获取AA列表"
// @Success 200 {object} response.Response{data=response.PageResult,msg=string} "获取成功"
// @Router /systemA/getSystemAList [get]
func (systemAApi *SystemAApi) GetSystemAList(c *gin.Context) {
	// 创建业务用Context
	ctx := c.Request.Context()

	var pageInfo systemReq.SystemASearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := systemAService.GetSystemAInfoList(ctx, pageInfo)
	if err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}

// GetSystemAPublic 不需要鉴权的AA接口
// @Tags SystemA
// @Summary 不需要鉴权的AA接口
// @Accept application/json
// @Produce application/json
// @Success 200 {object} response.Response{data=object,msg=string} "获取成功"
// @Router /systemA/getSystemAPublic [get]
func (systemAApi *SystemAApi) GetSystemAPublic(c *gin.Context) {
	// 创建业务用Context
	ctx := c.Request.Context()

	// 此接口不需要鉴权
	// 示例为返回了一个固定的消息接口，一般本接口用于C端服务，需要自己实现业务逻辑
	systemAService.GetSystemAPublic(ctx)
	response.OkWithDetailed(gin.H{
		"info": "不需要鉴权的AA接口信息",
	}, "获取成功", c)
}

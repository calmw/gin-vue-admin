package example

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/model/example"
	exampleReq "github.com/flipped-aurora/gin-vue-admin/server/model/example/request"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AmmSellRecordApi struct{}

// CreateAmmSellRecord 创建卖出记录
// @Tags AmmSellRecord
// @Summary 创建卖出记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body example.AmmSellRecord true "创建卖出记录"
// @Success 200 {object} response.Response{msg=string} "创建成功"
// @Router /ammSellRecord/createAmmSellRecord [post]
func (ammSellRecordApi *AmmSellRecordApi) CreateAmmSellRecord(c *gin.Context) {
	// 创建业务用Context
	ctx := c.Request.Context()

	var ammSellRecord example.AmmSellRecord
	err := c.ShouldBindJSON(&ammSellRecord)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = ammSellRecordService.CreateAmmSellRecord(ctx, &ammSellRecord)
	if err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("创建失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("创建成功", c)
}

// DeleteAmmSellRecord 删除卖出记录
// @Tags AmmSellRecord
// @Summary 删除卖出记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body example.AmmSellRecord true "删除卖出记录"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /ammSellRecord/deleteAmmSellRecord [delete]
func (ammSellRecordApi *AmmSellRecordApi) DeleteAmmSellRecord(c *gin.Context) {
	// 创建业务用Context
	ctx := c.Request.Context()

	id := c.Query("id")
	err := ammSellRecordService.DeleteAmmSellRecord(ctx, id)
	if err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// DeleteAmmSellRecordByIds 批量删除卖出记录
// @Tags AmmSellRecord
// @Summary 批量删除卖出记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Success 200 {object} response.Response{msg=string} "批量删除成功"
// @Router /ammSellRecord/deleteAmmSellRecordByIds [delete]
func (ammSellRecordApi *AmmSellRecordApi) DeleteAmmSellRecordByIds(c *gin.Context) {
	// 创建业务用Context
	ctx := c.Request.Context()

	ids := c.QueryArray("ids[]")
	err := ammSellRecordService.DeleteAmmSellRecordByIds(ctx, ids)
	if err != nil {
		global.GVA_LOG.Error("批量删除失败!", zap.Error(err))
		response.FailWithMessage("批量删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("批量删除成功", c)
}

// UpdateAmmSellRecord 更新卖出记录
// @Tags AmmSellRecord
// @Summary 更新卖出记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body example.AmmSellRecord true "更新卖出记录"
// @Success 200 {object} response.Response{msg=string} "更新成功"
// @Router /ammSellRecord/updateAmmSellRecord [put]
func (ammSellRecordApi *AmmSellRecordApi) UpdateAmmSellRecord(c *gin.Context) {
	// 从ctx获取标准context进行业务行为
	ctx := c.Request.Context()

	var ammSellRecord example.AmmSellRecord
	err := c.ShouldBindJSON(&ammSellRecord)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = ammSellRecordService.UpdateAmmSellRecord(ctx, ammSellRecord)
	if err != nil {
		global.GVA_LOG.Error("更新失败!", zap.Error(err))
		response.FailWithMessage("更新失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// FindAmmSellRecord 用id查询卖出记录
// @Tags AmmSellRecord
// @Summary 用id查询卖出记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param id query int true "用id查询卖出记录"
// @Success 200 {object} response.Response{data=example.AmmSellRecord,msg=string} "查询成功"
// @Router /ammSellRecord/findAmmSellRecord [get]
func (ammSellRecordApi *AmmSellRecordApi) FindAmmSellRecord(c *gin.Context) {
	// 创建业务用Context
	ctx := c.Request.Context()

	id := c.Query("id")
	reammSellRecord, err := ammSellRecordService.GetAmmSellRecord(ctx, id)
	if err != nil {
		global.GVA_LOG.Error("查询失败!", zap.Error(err))
		response.FailWithMessage("查询失败:"+err.Error(), c)
		return
	}
	response.OkWithData(reammSellRecord, c)
}

// GetAmmSellRecordList 分页获取卖出记录列表
// @Tags AmmSellRecord
// @Summary 分页获取卖出记录列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query exampleReq.AmmSellRecordSearch true "分页获取卖出记录列表"
// @Success 200 {object} response.Response{data=response.PageResult,msg=string} "获取成功"
// @Router /ammSellRecord/getAmmSellRecordList [get]
func (ammSellRecordApi *AmmSellRecordApi) GetAmmSellRecordList(c *gin.Context) {
	// 创建业务用Context
	ctx := c.Request.Context()

	var pageInfo exampleReq.AmmSellRecordSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := ammSellRecordService.GetAmmSellRecordInfoList(ctx, pageInfo)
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

// GetAmmSellRecordPublic 不需要鉴权的卖出记录接口
// @Tags AmmSellRecord
// @Summary 不需要鉴权的卖出记录接口
// @Accept application/json
// @Produce application/json
// @Success 200 {object} response.Response{data=object,msg=string} "获取成功"
// @Router /ammSellRecord/getAmmSellRecordPublic [get]
func (ammSellRecordApi *AmmSellRecordApi) GetAmmSellRecordPublic(c *gin.Context) {
	// 创建业务用Context
	ctx := c.Request.Context()

	// 此接口不需要鉴权
	// 示例为返回了一个固定的消息接口，一般本接口用于C端服务，需要自己实现业务逻辑
	ammSellRecordService.GetAmmSellRecordPublic(ctx)
	response.OkWithDetailed(gin.H{
		"info": "不需要鉴权的卖出记录接口信息",
	}, "获取成功", c)
}

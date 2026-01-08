import service from '@/utils/request'
// @Tags AmmSellRecord
// @Summary 创建卖出记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AmmSellRecord true "创建卖出记录"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"创建成功"}"
// @Router /ammSellRecord/createAmmSellRecord [post]
export const createAmmSellRecord = (data) => {
  return service({
    url: '/ammSellRecord/createAmmSellRecord',
    method: 'post',
    data
  })
}

// @Tags AmmSellRecord
// @Summary 删除卖出记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AmmSellRecord true "删除卖出记录"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /ammSellRecord/deleteAmmSellRecord [delete]
export const deleteAmmSellRecord = (params) => {
  return service({
    url: '/ammSellRecord/deleteAmmSellRecord',
    method: 'delete',
    params
  })
}

// @Tags AmmSellRecord
// @Summary 批量删除卖出记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "批量删除卖出记录"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /ammSellRecord/deleteAmmSellRecord [delete]
export const deleteAmmSellRecordByIds = (params) => {
  return service({
    url: '/ammSellRecord/deleteAmmSellRecordByIds',
    method: 'delete',
    params
  })
}

// @Tags AmmSellRecord
// @Summary 更新卖出记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AmmSellRecord true "更新卖出记录"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"更新成功"}"
// @Router /ammSellRecord/updateAmmSellRecord [put]
export const updateAmmSellRecord = (data) => {
  return service({
    url: '/ammSellRecord/updateAmmSellRecord',
    method: 'put',
    data
  })
}

// @Tags AmmSellRecord
// @Summary 用id查询卖出记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query model.AmmSellRecord true "用id查询卖出记录"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"查询成功"}"
// @Router /ammSellRecord/findAmmSellRecord [get]
export const findAmmSellRecord = (params) => {
  return service({
    url: '/ammSellRecord/findAmmSellRecord',
    method: 'get',
    params
  })
}

// @Tags AmmSellRecord
// @Summary 分页获取卖出记录列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.PageInfo true "分页获取卖出记录列表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /ammSellRecord/getAmmSellRecordList [get]
export const getAmmSellRecordList = (params) => {
  return service({
    url: '/ammSellRecord/getAmmSellRecordList',
    method: 'get',
    params
  })
}

// @Tags AmmSellRecord
// @Summary 不需要鉴权的卖出记录接口
// @Accept application/json
// @Produce application/json
// @Param data query exampleReq.AmmSellRecordSearch true "分页获取卖出记录列表"
// @Success 200 {object} response.Response{data=object,msg=string} "获取成功"
// @Router /ammSellRecord/getAmmSellRecordPublic [get]
export const getAmmSellRecordPublic = () => {
  return service({
    url: '/ammSellRecord/getAmmSellRecordPublic',
    method: 'get',
  })
}

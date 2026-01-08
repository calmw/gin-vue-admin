import service from '@/utils/request'
// @Tags AmmConfig
// @Summary 创建AMM配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AmmConfig true "创建AMM配置"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"创建成功"}"
// @Router /ammConfig/createAmmConfig [post]
export const createAmmConfig = (data) => {
  return service({
    url: '/ammConfig/createAmmConfig',
    method: 'post',
    data
  })
}

// @Tags AmmConfig
// @Summary 删除AMM配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AmmConfig true "删除AMM配置"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /ammConfig/deleteAmmConfig [delete]
export const deleteAmmConfig = (params) => {
  return service({
    url: '/ammConfig/deleteAmmConfig',
    method: 'delete',
    params
  })
}

// @Tags AmmConfig
// @Summary 批量删除AMM配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "批量删除AMM配置"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /ammConfig/deleteAmmConfig [delete]
export const deleteAmmConfigByIds = (params) => {
  return service({
    url: '/ammConfig/deleteAmmConfigByIds',
    method: 'delete',
    params
  })
}

// @Tags AmmConfig
// @Summary 更新AMM配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AmmConfig true "更新AMM配置"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"更新成功"}"
// @Router /ammConfig/updateAmmConfig [put]
export const updateAmmConfig = (data) => {
  return service({
    url: '/ammConfig/updateAmmConfig',
    method: 'put',
    data
  })
}

// @Tags AmmConfig
// @Summary 用id查询AMM配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query model.AmmConfig true "用id查询AMM配置"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"查询成功"}"
// @Router /ammConfig/findAmmConfig [get]
export const findAmmConfig = (params) => {
  return service({
    url: '/ammConfig/findAmmConfig',
    method: 'get',
    params
  })
}

// @Tags AmmConfig
// @Summary 分页获取AMM配置列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.PageInfo true "分页获取AMM配置列表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /ammConfig/getAmmConfigList [get]
export const getAmmConfigList = (params) => {
  return service({
    url: '/ammConfig/getAmmConfigList',
    method: 'get',
    params
  })
}

// @Tags AmmConfig
// @Summary 不需要鉴权的AMM配置接口
// @Accept application/json
// @Produce application/json
// @Param data query exampleReq.AmmConfigSearch true "分页获取AMM配置列表"
// @Success 200 {object} response.Response{data=object,msg=string} "获取成功"
// @Router /ammConfig/getAmmConfigPublic [get]
export const getAmmConfigPublic = () => {
  return service({
    url: '/ammConfig/getAmmConfigPublic',
    method: 'get',
  })
}

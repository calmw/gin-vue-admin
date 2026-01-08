import service from '@/utils/request'
// @Tags AmmEoaMonitorAddress
// @Summary 创建EOA监控地址表表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AmmEoaMonitorAddress true "创建EOA监控地址表表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"创建成功"}"
// @Router /ammEoaMonitorAddress/createAmmEoaMonitorAddress [post]
export const createAmmEoaMonitorAddress = (data) => {
  return service({
    url: '/ammEoaMonitorAddress/createAmmEoaMonitorAddress',
    method: 'post',
    data
  })
}

// @Tags AmmEoaMonitorAddress
// @Summary 删除EOA监控地址表表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AmmEoaMonitorAddress true "删除EOA监控地址表表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /ammEoaMonitorAddress/deleteAmmEoaMonitorAddress [delete]
export const deleteAmmEoaMonitorAddress = (params) => {
  return service({
    url: '/ammEoaMonitorAddress/deleteAmmEoaMonitorAddress',
    method: 'delete',
    params
  })
}

// @Tags AmmEoaMonitorAddress
// @Summary 批量删除EOA监控地址表表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "批量删除EOA监控地址表表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /ammEoaMonitorAddress/deleteAmmEoaMonitorAddress [delete]
export const deleteAmmEoaMonitorAddressByIds = (params) => {
  return service({
    url: '/ammEoaMonitorAddress/deleteAmmEoaMonitorAddressByIds',
    method: 'delete',
    params
  })
}

// @Tags AmmEoaMonitorAddress
// @Summary 更新EOA监控地址表表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AmmEoaMonitorAddress true "更新EOA监控地址表表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"更新成功"}"
// @Router /ammEoaMonitorAddress/updateAmmEoaMonitorAddress [put]
export const updateAmmEoaMonitorAddress = (data) => {
  return service({
    url: '/ammEoaMonitorAddress/updateAmmEoaMonitorAddress',
    method: 'put',
    data
  })
}

// @Tags AmmEoaMonitorAddress
// @Summary 用id查询EOA监控地址表表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query model.AmmEoaMonitorAddress true "用id查询EOA监控地址表表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"查询成功"}"
// @Router /ammEoaMonitorAddress/findAmmEoaMonitorAddress [get]
export const findAmmEoaMonitorAddress = (params) => {
  return service({
    url: '/ammEoaMonitorAddress/findAmmEoaMonitorAddress',
    method: 'get',
    params
  })
}

// @Tags AmmEoaMonitorAddress
// @Summary 分页获取EOA监控地址表表列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.PageInfo true "分页获取EOA监控地址表表列表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /ammEoaMonitorAddress/getAmmEoaMonitorAddressList [get]
export const getAmmEoaMonitorAddressList = (params) => {
  return service({
    url: '/ammEoaMonitorAddress/getAmmEoaMonitorAddressList',
    method: 'get',
    params
  })
}

// @Tags AmmEoaMonitorAddress
// @Summary 不需要鉴权的EOA监控地址表表接口
// @Accept application/json
// @Produce application/json
// @Param data query exampleReq.AmmEoaMonitorAddressSearch true "分页获取EOA监控地址表表列表"
// @Success 200 {object} response.Response{data=object,msg=string} "获取成功"
// @Router /ammEoaMonitorAddress/getAmmEoaMonitorAddressPublic [get]
export const getAmmEoaMonitorAddressPublic = () => {
  return service({
    url: '/ammEoaMonitorAddress/getAmmEoaMonitorAddressPublic',
    method: 'get',
  })
}

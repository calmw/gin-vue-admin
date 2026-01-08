import service from '@/utils/request'
// @Tags SystemA
// @Summary 创建AA
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.SystemA true "创建AA"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"创建成功"}"
// @Router /systemA/createSystemA [post]
export const createSystemA = (data) => {
  return service({
    url: '/systemA/createSystemA',
    method: 'post',
    data
  })
}

// @Tags SystemA
// @Summary 删除AA
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.SystemA true "删除AA"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /systemA/deleteSystemA [delete]
export const deleteSystemA = (params) => {
  return service({
    url: '/systemA/deleteSystemA',
    method: 'delete',
    params
  })
}

// @Tags SystemA
// @Summary 批量删除AA
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "批量删除AA"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /systemA/deleteSystemA [delete]
export const deleteSystemAByIds = (params) => {
  return service({
    url: '/systemA/deleteSystemAByIds',
    method: 'delete',
    params
  })
}

// @Tags SystemA
// @Summary 更新AA
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.SystemA true "更新AA"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"更新成功"}"
// @Router /systemA/updateSystemA [put]
export const updateSystemA = (data) => {
  return service({
    url: '/systemA/updateSystemA',
    method: 'put',
    data
  })
}

// @Tags SystemA
// @Summary 用id查询AA
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query model.SystemA true "用id查询AA"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"查询成功"}"
// @Router /systemA/findSystemA [get]
export const findSystemA = (params) => {
  return service({
    url: '/systemA/findSystemA',
    method: 'get',
    params
  })
}

// @Tags SystemA
// @Summary 分页获取AA列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.PageInfo true "分页获取AA列表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /systemA/getSystemAList [get]
export const getSystemAList = (params) => {
  return service({
    url: '/systemA/getSystemAList',
    method: 'get',
    params
  })
}

// @Tags SystemA
// @Summary 不需要鉴权的AA接口
// @Accept application/json
// @Produce application/json
// @Param data query systemReq.SystemASearch true "分页获取AA列表"
// @Success 200 {object} response.Response{data=object,msg=string} "获取成功"
// @Router /systemA/getSystemAPublic [get]
export const getSystemAPublic = () => {
  return service({
    url: '/systemA/getSystemAPublic',
    method: 'get',
  })
}

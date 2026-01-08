import service from '@/utils/request'
// @Tags Ann
// @Summary 创建Ann
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.Ann true "创建Ann"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"创建成功"}"
// @Router /ann/createAnn [post]
export const createAnn = (data) => {
  return service({
    url: '/ann/createAnn',
    method: 'post',
    data
  })
}

// @Tags Ann
// @Summary 删除Ann
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.Ann true "删除Ann"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /ann/deleteAnn [delete]
export const deleteAnn = (params) => {
  return service({
    url: '/ann/deleteAnn',
    method: 'delete',
    params
  })
}

// @Tags Ann
// @Summary 批量删除Ann
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.IdsReq true "批量删除Ann"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /ann/deleteAnn [delete]
export const deleteAnnByIds = (params) => {
  return service({
    url: '/ann/deleteAnnByIds',
    method: 'delete',
    params
  })
}

// @Tags Ann
// @Summary 更新Ann
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.Ann true "更新Ann"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"更新成功"}"
// @Router /ann/updateAnn [put]
export const updateAnn = (data) => {
  return service({
    url: '/ann/updateAnn',
    method: 'put',
    data
  })
}

// @Tags Ann
// @Summary 用id查询Ann
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query model.Ann true "用id查询Ann"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"查询成功"}"
// @Router /ann/findAnn [get]
export const findAnn = (params) => {
  return service({
    url: '/ann/findAnn',
    method: 'get',
    params
  })
}

// @Tags Ann
// @Summary 分页获取Ann列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.PageInfo true "分页获取Ann列表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /ann/getAnnList [get]
export const getAnnList = (params) => {
  return service({
    url: '/ann/getAnnList',
    method: 'get',
    params
  })
}
// @Tags Ann
// @Summary 不需要鉴权的Ann接口
// @Accept application/json
// @Produce application/json
// @Param data query request.AnnSearch true "分页获取Ann列表"
// @Success 200 {object} response.Response{data=object,msg=string} "获取成功"
// @Router /ann/getAnnPublic [get]
export const getAnnPublic = () => {
  return service({
    url: '/ann/getAnnPublic',
    method: 'get',
  })
}

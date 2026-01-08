package system

import (
	"context"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	systemReq "github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
)

type SystemAService struct{}

// CreateSystemA 创建AA记录
// Author [yourname](https://github.com/yourname)
func (systemAService *SystemAService) CreateSystemA(ctx context.Context, systemA *system.SystemA) (err error) {
	err = global.GVA_DB.Create(systemA).Error
	return err
}

// DeleteSystemA 删除AA记录
// Author [yourname](https://github.com/yourname)
func (systemAService *SystemAService) DeleteSystemA(ctx context.Context, ID string) (err error) {
	err = global.GVA_DB.Delete(&system.SystemA{}, "id = ?", ID).Error
	return err
}

// DeleteSystemAByIds 批量删除AA记录
// Author [yourname](https://github.com/yourname)
func (systemAService *SystemAService) DeleteSystemAByIds(ctx context.Context, IDs []string) (err error) {
	err = global.GVA_DB.Delete(&[]system.SystemA{}, "id in ?", IDs).Error
	return err
}

// UpdateSystemA 更新AA记录
// Author [yourname](https://github.com/yourname)
func (systemAService *SystemAService) UpdateSystemA(ctx context.Context, systemA system.SystemA) (err error) {
	err = global.GVA_DB.Model(&system.SystemA{}).Where("id = ?", systemA.ID).Updates(&systemA).Error
	return err
}

// GetSystemA 根据ID获取AA记录
// Author [yourname](https://github.com/yourname)
func (systemAService *SystemAService) GetSystemA(ctx context.Context, ID string) (systemA system.SystemA, err error) {
	err = global.GVA_DB.Where("id = ?", ID).First(&systemA).Error
	return
}

// GetSystemAInfoList 分页获取AA记录
// Author [yourname](https://github.com/yourname)
func (systemAService *SystemAService) GetSystemAInfoList(ctx context.Context, info systemReq.SystemASearch) (list []system.SystemA, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// 创建db
	db := global.GVA_DB.Model(&system.SystemA{})
	var systemAs []system.SystemA
	// 如果有条件搜索 下方会自动创建搜索语句
	if len(info.CreatedAtRange) == 2 {
		db = db.Where("created_at BETWEEN ? AND ?", info.CreatedAtRange[0], info.CreatedAtRange[1])
	}

	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Find(&systemAs).Error
	return systemAs, total, err
}
func (systemAService *SystemAService) GetSystemAPublic(ctx context.Context) {
	// 此方法为获取数据源定义的数据
	// 请自行实现
}

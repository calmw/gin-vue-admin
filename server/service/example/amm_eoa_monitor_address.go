package example

import (
	"context"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/example"
	exampleReq "github.com/flipped-aurora/gin-vue-admin/server/model/example/request"
)

type AmmEoaMonitorAddressService struct{}

// CreateAmmEoaMonitorAddress 创建EOA监控地址表表记录
// Author [yourname](https://github.com/yourname)
func (ammEoaMonitorAddressService *AmmEoaMonitorAddressService) CreateAmmEoaMonitorAddress(ctx context.Context, ammEoaMonitorAddress *example.AmmEoaMonitorAddress) (err error) {
	err = global.GVA_DB.Create(ammEoaMonitorAddress).Error
	return err
}

// DeleteAmmEoaMonitorAddress 删除EOA监控地址表表记录
// Author [yourname](https://github.com/yourname)
func (ammEoaMonitorAddressService *AmmEoaMonitorAddressService) DeleteAmmEoaMonitorAddress(ctx context.Context, id string) (err error) {
	err = global.GVA_DB.Delete(&example.AmmEoaMonitorAddress{}, "id = ?", id).Error
	return err
}

// DeleteAmmEoaMonitorAddressByIds 批量删除EOA监控地址表表记录
// Author [yourname](https://github.com/yourname)
func (ammEoaMonitorAddressService *AmmEoaMonitorAddressService) DeleteAmmEoaMonitorAddressByIds(ctx context.Context, ids []string) (err error) {
	err = global.GVA_DB.Delete(&[]example.AmmEoaMonitorAddress{}, "id in ?", ids).Error
	return err
}

// UpdateAmmEoaMonitorAddress 更新EOA监控地址表表记录
// Author [yourname](https://github.com/yourname)
func (ammEoaMonitorAddressService *AmmEoaMonitorAddressService) UpdateAmmEoaMonitorAddress(ctx context.Context, ammEoaMonitorAddress example.AmmEoaMonitorAddress) (err error) {
	err = global.GVA_DB.Model(&example.AmmEoaMonitorAddress{}).Where("id = ?", ammEoaMonitorAddress.Id).Updates(&ammEoaMonitorAddress).Error
	return err
}

// GetAmmEoaMonitorAddress 根据id获取EOA监控地址表表记录
// Author [yourname](https://github.com/yourname)
func (ammEoaMonitorAddressService *AmmEoaMonitorAddressService) GetAmmEoaMonitorAddress(ctx context.Context, id string) (ammEoaMonitorAddress example.AmmEoaMonitorAddress, err error) {
	err = global.GVA_DB.Where("id = ?", id).First(&ammEoaMonitorAddress).Error
	return
}

// GetAmmEoaMonitorAddressInfoList 分页获取EOA监控地址表表记录
// Author [yourname](https://github.com/yourname)
func (ammEoaMonitorAddressService *AmmEoaMonitorAddressService) GetAmmEoaMonitorAddressInfoList(ctx context.Context, info exampleReq.AmmEoaMonitorAddressSearch) (list []example.AmmEoaMonitorAddress, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// 创建db
	db := global.GVA_DB.Model(&example.AmmEoaMonitorAddress{})
	var ammEoaMonitorAddresss []example.AmmEoaMonitorAddress
	// 如果有条件搜索 下方会自动创建搜索语句

	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Find(&ammEoaMonitorAddresss).Error
	return ammEoaMonitorAddresss, total, err
}
func (ammEoaMonitorAddressService *AmmEoaMonitorAddressService) GetAmmEoaMonitorAddressPublic(ctx context.Context) {
	// 此方法为获取数据源定义的数据
	// 请自行实现
}

package example

import (
	"context"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/example"
	exampleReq "github.com/flipped-aurora/gin-vue-admin/server/model/example/request"
)

type AmmSellRecordService struct{}

// CreateAmmSellRecord 创建卖出记录记录
// Author [yourname](https://github.com/yourname)
func (ammSellRecordService *AmmSellRecordService) CreateAmmSellRecord(ctx context.Context, ammSellRecord *example.AmmSellRecord) (err error) {
	err = global.GVA_DB.Create(ammSellRecord).Error
	return err
}

// DeleteAmmSellRecord 删除卖出记录记录
// Author [yourname](https://github.com/yourname)
func (ammSellRecordService *AmmSellRecordService) DeleteAmmSellRecord(ctx context.Context, id string) (err error) {
	err = global.GVA_DB.Delete(&example.AmmSellRecord{}, "id = ?", id).Error
	return err
}

// DeleteAmmSellRecordByIds 批量删除卖出记录记录
// Author [yourname](https://github.com/yourname)
func (ammSellRecordService *AmmSellRecordService) DeleteAmmSellRecordByIds(ctx context.Context, ids []string) (err error) {
	err = global.GVA_DB.Delete(&[]example.AmmSellRecord{}, "id in ?", ids).Error
	return err
}

// UpdateAmmSellRecord 更新卖出记录记录
// Author [yourname](https://github.com/yourname)
func (ammSellRecordService *AmmSellRecordService) UpdateAmmSellRecord(ctx context.Context, ammSellRecord example.AmmSellRecord) (err error) {
	err = global.GVA_DB.Model(&example.AmmSellRecord{}).Where("id = ?", ammSellRecord.Id).Updates(&ammSellRecord).Error
	return err
}

// GetAmmSellRecord 根据id获取卖出记录记录
// Author [yourname](https://github.com/yourname)
func (ammSellRecordService *AmmSellRecordService) GetAmmSellRecord(ctx context.Context, id string) (ammSellRecord example.AmmSellRecord, err error) {
	err = global.GVA_DB.Where("id = ?", id).First(&ammSellRecord).Error
	return
}

// GetAmmSellRecordInfoList 分页获取卖出记录记录
// Author [yourname](https://github.com/yourname)
func (ammSellRecordService *AmmSellRecordService) GetAmmSellRecordInfoList(ctx context.Context, info exampleReq.AmmSellRecordSearch) (list []example.AmmSellRecord, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// 创建db
	db := global.GVA_DB.Model(&example.AmmSellRecord{})
	var ammSellRecords []example.AmmSellRecord
	// 如果有条件搜索 下方会自动创建搜索语句

	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Find(&ammSellRecords).Error
	return ammSellRecords, total, err
}
func (ammSellRecordService *AmmSellRecordService) GetAmmSellRecordPublic(ctx context.Context) {
	// 此方法为获取数据源定义的数据
	// 请自行实现
}

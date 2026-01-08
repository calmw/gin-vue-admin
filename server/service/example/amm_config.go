package example

import (
	"context"
	"fmt"
	"os"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	binding "github.com/flipped-aurora/gin-vue-admin/server/contract"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/example"
	exampleReq "github.com/flipped-aurora/gin-vue-admin/server/model/example/request"
)

type AmmConfigService struct{}

// CreateAmmConfig 创建AMM配置记录
// Author [yourname](https://github.com/yourname)
func (ammConfigService *AmmConfigService) CreateAmmConfig(ctx context.Context, ammConfig *example.AmmConfig) (err error) {
	err = global.GVA_DB.Create(ammConfig).Error
	return err
}

// DeleteAmmConfig 删除AMM配置记录
// Author [yourname](https://github.com/yourname)
func (ammConfigService *AmmConfigService) DeleteAmmConfig(ctx context.Context, id string) (err error) {
	err = global.GVA_DB.Delete(&example.AmmConfig{}, "id = ?", id).Error
	return err
}

// DeleteAmmConfigByIds 批量删除AMM配置记录
// Author [yourname](https://github.com/yourname)
func (ammConfigService *AmmConfigService) DeleteAmmConfigByIds(ctx context.Context, ids []string) (err error) {
	err = global.GVA_DB.Delete(&[]example.AmmConfig{}, "id in ?", ids).Error
	return err
}

// UpdateAmmConfig 更新AMM配置记录
// Author [yourname](https://github.com/yourname)
func (ammConfigService *AmmConfigService) UpdateAmmConfig(ctx context.Context, ammConfig example.AmmConfig) (err error) {
	err = global.GVA_DB.Model(&example.AmmConfig{}).Where("id = ?", ammConfig.Id).Updates(&ammConfig).Error
	return err
}

// GetAmmConfig 根据id获取AMM配置记录
// Author [yourname](https://github.com/yourname)
func (ammConfigService *AmmConfigService) GetAmmConfig(ctx context.Context, id string) (ammConfig example.AmmConfig, err error) {
	err = global.GVA_DB.Where("id = ?", id).First(&ammConfig).Error
	return
}

// GetAmmConfigInfoList 分页获取AMM配置记录
// Author [yourname](https://github.com/yourname)
func (ammConfigService *AmmConfigService) GetAmmConfigInfoList(ctx context.Context, info exampleReq.AmmConfigSearch) (list []example.AmmConfig, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// 创建db
	db := global.GVA_DB.Model(&example.AmmConfig{})
	var ammConfigs []example.AmmConfig
	// 如果有条件搜索 下方会自动创建搜索语句

	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Find(&ammConfigs).Error
	// AMM
	rpc := os.Getenv("RPC")
	ammAddress := os.Getenv("AMM_ADDRESS")
	fmt.Println("~~~~~~111", rpc, ammAddress)
	cli, err1 := ethclient.Dial(rpc)
	amm, err2 := binding.NewAmm(common.HexToAddress(ammAddress), cli)
	if err1 == nil || err2 == nil && amm != nil {
		// 获取接受USDC地址
		receiver, err := amm.Receiver(nil)
		if err == nil && len(ammConfigs) > 0 {
			recvAddr := receiver.String()
			ammConfigs[0].AmmUsdcReceiver = &recvAddr
		}
		// 获取自动卖出比例
		percentage, err := amm.SellPercentage(nil)
		if err == nil && len(ammConfigs) > 0 {
			percent := percentage.String()
			ammConfigs[0].AmmAutoSalePercent = &percent
		}
	}
	return ammConfigs, total, err
}
func (ammConfigService *AmmConfigService) GetAmmConfigPublic(ctx context.Context) {
	// 此方法为获取数据源定义的数据
	// 请自行实现
}

// 自动生成模板AmmSellRecord
package example

import (
	"time"
)

// 卖出记录 结构体  AmmSellRecord
type AmmSellRecord struct {
	Id                *int64     `json:"id" form:"id" gorm:"primarykey;comment:主键ID;column:id;"`                                                          //主键ID
	CycleId           *string    `json:"cycleId" form:"cycleId" gorm:"comment:周期ID;column:cycle_id;size:50;"`                                             //周期ID
	AmmConfigId       *int64     `json:"ammConfigId" form:"ammConfigId" gorm:"comment:关联的AMM配置ID;column:amm_config_id;"`                                  //关联的AMM配置ID
	TotalTokenIn      *float64   `json:"totalTokenIn" form:"totalTokenIn" gorm:"comment:入金token总数;column:total_token_in;"`                                //入金token总数
	SellRatio         *float64   `json:"sellRatio" form:"sellRatio" gorm:"comment:执行时从合约读取的卖出比例;column:sell_ratio;"`                                      //执行时从合约读取的卖出比例
	TokenAmountToSell *float64   `json:"tokenAmountToSell" form:"tokenAmountToSell" gorm:"comment:计划卖出token数量;column:token_amount_to_sell;"`              //计划卖出token数量
	UsdcReceived      *float64   `json:"usdcReceived" form:"usdcReceived" gorm:"comment:实际收到的USDC数量;column:usdc_received;"`                               //实际收到的USDC数量
	TransactionHash   *string    `json:"transactionHash" form:"transactionHash" gorm:"comment:卖出交易hash;column:transaction_hash;size:66;"`                 //卖出交易hash
	SellStatus        *string    `json:"sellStatus" form:"sellStatus" gorm:"comment:卖出状态: pending/processing/success/failed;column:sell_status;size:20;"` //卖出状态: pending/processing/success/failed
	ContractEnabled   *bool      `json:"contractEnabled" form:"contractEnabled" gorm:"comment:执行时合约是否开启;column:contract_enabled;"`                        //执行时合约是否开启
	ErrorMessage      *string    `json:"errorMessage" form:"errorMessage" gorm:"comment:错误信息;column:error_message;"`                                      //错误信息
	GasUsed           *int64     `json:"gasUsed" form:"gasUsed" gorm:"comment:消耗的gas;column:gas_used;"`                                                   //消耗的gas
	GasPrice          *float64   `json:"gasPrice" form:"gasPrice" gorm:"comment:gas价格(wei);column:gas_price;"`                                            //gas价格(wei)
	ExecutedAt        *time.Time `json:"executedAt" form:"executedAt" gorm:"comment:执行时间;column:executed_at;"`                                            //执行时间
	CreatedAt         *time.Time `json:"createdAt" form:"createdAt" gorm:"comment:创建时间;column:created_at;"`                                               //创建时间
	UpdatedAt         *time.Time `json:"updatedAt" form:"updatedAt" gorm:"comment:更新时间;column:updated_at;"`                                               //更新时间
	IsDeleted         *bool      `json:"isDeleted" form:"isDeleted" gorm:"comment:是否删除（软删除）;column:is_deleted;"`                                          //是否删除（软删除）
}

// TableName 卖出记录 AmmSellRecord自定义表名 amm_sell_record
func (AmmSellRecord) TableName() string {
	return "amm_sell_record"
}

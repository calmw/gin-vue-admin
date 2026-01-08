// 自动生成模板AmmConfig
package example

import (
	"time"
)

// AMM配置 结构体  AmmConfig
type AmmConfig struct {
	Id                 *int64     `json:"id" form:"id" gorm:"primarykey;comment:主键ID;column:id;"`                                                        //主键ID
	AmmContractAddress *string    `json:"ammContractAddress" form:"ammContractAddress" gorm:"comment:AMM合约地址，唯一标识;column:amm_contract_address;size:42;"` //AMM合约地址，唯一标识
	CycleMinutes       *int64     `json:"cycleMinutes" form:"cycleMinutes" gorm:"comment:扫链和卖出的执行周期，单位分钟;column:cycle_minutes;"`                         //扫链和卖出的执行周期，单位分钟
	AmmUsdcReceiver    *string    `json:"ammUsdcReceiver"  `                                                                                             //扫链和卖出的执行周期，单位分钟
	AmmAutoSalePercent *string    `json:"ammAutoSalePercent" `                                                                                           //扫链和卖出的执行周期，单位分钟
	AlertThreshold     *float64   `json:"alertThreshold" form:"alertThreshold" gorm:"comment:报警阈值，暂不使用;column:alert_threshold;"`                         //报警阈值，暂不使用
	IsEnabled          *bool      `json:"isEnabled" form:"isEnabled" gorm:"comment:是否启用该配置;column:is_enabled;"`                                          //是否启用该配置
	CreatedAt          *time.Time `json:"createdAt" form:"createdAt" gorm:"comment:创建时间;column:created_at;"`                                             //创建时间
	UpdatedAt          *time.Time `json:"updatedAt" form:"updatedAt" gorm:"comment:更新时间;column:updated_at;"`                                             //更新时间
	IsDeleted          *bool      `json:"isDeleted" form:"isDeleted" gorm:"comment:是否删除（软删除）;column:is_deleted;"`                                        //是否删除（软删除）
}

// TableName AMM配置 AmmConfig自定义表名 amm_config
func (AmmConfig) TableName() string {
	return "amm_config"
}

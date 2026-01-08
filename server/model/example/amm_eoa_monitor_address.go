// 自动生成模板AmmEoaMonitorAddress
package example

import (
	"time"
)

// EOA监控地址表表 结构体  AmmEoaMonitorAddress
type AmmEoaMonitorAddress struct {
	Id               *int64     `json:"id" form:"id" gorm:"primarykey;comment:主键ID;column:id;"`                                                   //主键ID
	AmmConfigId      *int64     `json:"ammConfigId" form:"ammConfigId" gorm:"comment:关联的AMM配置ID;column:amm_config_id;"`                           //关联的AMM配置ID
	EoaAddress       *string    `json:"eoaAddress" form:"eoaAddress" gorm:"comment:EOA钱包地址;column:eoa_address;size:42;"`                          //EOA钱包地址
	LastScannedBlock *int64     `json:"lastScannedBlock" form:"lastScannedBlock" gorm:"comment:该地址上次扫描到的最大区块号，用于增量扫描;column:last_scanned_block;"` //该地址上次扫描到的最大区块号，用于增量扫描
	IsActive         *bool      `json:"isActive" form:"isActive" gorm:"comment:是否激活监控;column:is_active;"`                                         //是否激活监控
	CreatedAt        *time.Time `json:"createdAt" form:"createdAt" gorm:"comment:创建时间;column:created_at;"`                                        //创建时间
	UpdatedAt        *time.Time `json:"updatedAt" form:"updatedAt" gorm:"comment:更新时间;column:updated_at;"`                                        //更新时间
	IsDeleted        *bool      `json:"isDeleted" form:"isDeleted" gorm:"comment:是否删除（软删除）;column:is_deleted;"`                                   //是否删除（软删除）
}

// TableName EOA监控地址表表 AmmEoaMonitorAddress自定义表名 amm_eoa_monitor_address
func (AmmEoaMonitorAddress) TableName() string {
	return "amm_eoa_monitor_address"
}

// 自动生成模板SystemA
package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// AA 结构体  SystemA
type SystemA struct {
	global.GVA_MODEL
	A *string `json:"a" form:"a" gorm:"comment:AAAA;column:A;size:100;"` //A
}

// TableName AA SystemA自定义表名 system_a
func (SystemA) TableName() string {
	return "system_a"
}

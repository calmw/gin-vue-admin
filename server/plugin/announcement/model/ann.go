package model

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// Ann Ann 结构体
type Ann struct {
	global.GVA_MODEL
	Ann *string `json:"aaa" form:"aaa" gorm:"column:ann;size:100;"` //Ann
}

// TableName Ann Ann自定义表名 ann
func (Ann) TableName() string {
	return "ann"
}

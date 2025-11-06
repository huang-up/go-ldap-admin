package model

import (
	"gorm.io/gorm"
)

// MyItem 我的项目模型，对应 tb_my_item 表
type MyItem struct {
	gorm.Model
	Sort   int  `gorm:"type:int(11);comment:'排序'" json:"sort"`
	UserId uint `gorm:"type:bigint(20) unsigned;comment:'用户ID'" json:"userId"`
	ItemId uint `gorm:"type:bigint(20) unsigned;comment:'项目ID'" json:"itemId"`
}

// TableName 指定表名
func (m *MyItem) TableName() string {
	return "tb_my_item"
}

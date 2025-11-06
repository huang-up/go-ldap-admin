package model

import (
	"gorm.io/gorm"
)

type Category struct {
	gorm.Model
	Name string `gorm:"type:varchar(255);comment:'名称'" json:"name"`
	Sort int    `gorm:"type:int(11);comment:'顺序'" json:"sort"`
}

func (m *Category) TableName() string {
	return "tb_category"
}

package model

import (
	"gorm.io/gorm"
)

type Item struct {
	gorm.Model
	IsBanner   bool   `gorm:"type:tinyint(4);default:0;comment:'是否为banner'" json:"isBanner"`
	BannerImg  string `gorm:"type:varchar(255);comment:'banner图片'" json:"bannerImg"`
	BannerSort int    `gorm:"type:int(11);comment:'banner排序'" json:"bannerSort"`
	CategoryId int64  `gorm:"type:bigint(20) unsigned;not null;comment:'分类ID'" json:"categoryId"`
	Name       string `gorm:"type:varchar(255);comment:'名称'" json:"name"`
	Url        string `gorm:"type:varchar(255);comment:'链接'" json:"url"`
	Img        string `gorm:"type:varchar(255);comment:'图片'" json:"img"`
	Sort       int    `gorm:"type:int(11);default:-1;comment:'排序'" json:"sort"`
}

func (m *Item) TableName() string {
	return "tb_item"
}

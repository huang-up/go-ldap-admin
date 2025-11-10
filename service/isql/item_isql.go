package isql

import (
	"github.com/eryajf/go-ldap-admin/model"
	"github.com/eryajf/go-ldap-admin/model/request"
	"github.com/eryajf/go-ldap-admin/public/common"
)

type ItemService struct{}

// List 获取item列表
func (s ItemService) List(req *request.ItemListReq) ([]*model.Item, error) {
	var list []*model.Item
	db := common.DB.Model(&model.Item{}).Order("sort DESC")
	if req.SearchText != "" {
		db = db.Where("name LIKE ?", "%"+req.SearchText+"%").Or("url LIKE ?", "%"+req.SearchText+"%")
	}
	if req.IsBanner != nil {
		db = db.Where("is_banner = ?", req.IsBanner)
	}
	err := db.Find(&list).Error
	return list, err
}

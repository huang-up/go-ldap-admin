package isql

import (
	"github.com/eryajf/go-ldap-admin/model"
	"github.com/eryajf/go-ldap-admin/model/request"
	"github.com/eryajf/go-ldap-admin/public/common"
)

type CategoryService struct{}

// List 获取数据列表
func (s CategoryService) List(req *request.CategoryListReq) ([]*model.Category, error) {
	var list []*model.Category
	db := common.DB.Model(&model.Category{}).Order("sort DESC")

	err := db.Find(&list).Error
	return list, err
}
